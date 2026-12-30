package cli

// T-007 / FR-003..FR-006 / FR-015 / API-06: `start` background session wiring.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

const backgroundDaemonArg = "--wgshift-daemon"

func startSessionCommand(args []string, ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	flags := flag.NewFlagSet("start", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "start" accepts no arguments`)
	}
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := state.LoadPoolStateFor(ctx.statePath(), p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return renderReadError(ctx.stderr, err, "state")
	}

	r := ctx.opts.newRunner()
	if err := ctx.opts.checkPrivilege(); err != nil {
		return writeCLIError(ctx.stderr, config.CodePermissionDenied, err.Error(),
			configErrorHint(config.CodePermissionDenied))
	}
	exists, err := r.InterfaceExists(cfg.Interface)
	if err != nil {
		code := errorCode(err)
		if code == "" {
			if errors.Is(err, fs.ErrPermission) {
				code = config.CodePermissionDenied
			} else {
				code = daemon.CodeInterfaceMissing
			}
		}
		return writeCLIError(ctx.stderr, code,
			fmt.Sprintf("check interface %s: %v", cfg.Interface, err),
			configErrorHint(code))
	}
	if !exists {
		return writeCLIError(ctx.stderr, daemon.CodeInterfaceMissing,
			fmt.Sprintf("interface %s not found", cfg.Interface),
			configErrorHint(daemon.CodeInterfaceMissing))
	}
	held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
	if err != nil {
		return renderReadError(ctx.stderr, err, "session lock")
	}
	if held {
		return writeCLIError(ctx.stderr, state.CodeRunActive,
			"another session is active", configErrorHint(state.CodeRunActive))
	}
	return launchBackgroundSession(ctx)
}

func launchBackgroundSession(ctx commandContext) int {
	exe, err := os.Executable()
	if err != nil {
		return writeCLIError(ctx.stderr, daemon.CodeStartFailed,
			fmt.Sprintf("locate executable: %v", err), configErrorHint(daemon.CodeStartFailed))
	}
	resultPath := state.StartResultPath(ctx.dataDir)
	_ = os.Remove(resultPath)
	defer func() { _ = os.Remove(resultPath) }()
	logPath := state.LogPath(ctx.dataDir)
	args := []string{"--data-dir", ctx.dataDir, backgroundDaemonArg}
	if err := ctx.opts.spawnBackground(exe, args, logPath); err != nil {
		return writeCLIError(ctx.stderr, daemon.CodeStartFailed,
			fmt.Sprintf("start background session: %v", err), configErrorHint(daemon.CodeStartFailed))
	}
	deadline := time.Now().Add(ctx.opts.startTimeout)
	for {
		result, err := state.ReadStartResult(resultPath)
		switch {
		case err == nil:
			if !result.OK {
				code := result.ErrorCode
				if code == "" {
					code = daemon.CodeStartFailed
				}
				return writeCLIError(ctx.stderr, code, result.Message, configErrorHint(code))
			}
			if _, err := fmt.Fprintf(ctx.stdout, "Session started in background\nProfile: %s\nLog: %s\n", ctx.profile, logPath); err != nil {
				return 1
			}
			return 0
		case !errors.Is(err, fs.ErrNotExist):
			return writeCLIError(ctx.stderr, state.CodeInvalidState, err.Error(), configErrorHint(state.CodeInvalidState))
		}
		if !time.Now().Before(deadline) {
			return writeCLIError(ctx.stderr, codeTimeout,
				fmt.Sprintf("background session not ready within %s", ctx.opts.startTimeout),
				configErrorHint(codeTimeout))
		}
		time.Sleep(ctx.opts.startPoll)
	}
}

// runBackgroundSession is the internal daemon child started by start.
func runBackgroundSession(ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return failBackgroundStart(ctx, &daemon.Error{Code: config.CodePermissionDenied,
			Message: "this command requires administrator/root privileges"})
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return failBackgroundStart(ctx, err)
	}
	if _, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen); err != nil {
		return failBackgroundStart(ctx, err)
	}
	r := ctx.opts.newRunner()
	if err := ctx.opts.checkPrivilege(); err != nil {
		code := errorCode(err)
		if code == "" {
			code = config.CodePermissionDenied
		}
		return failBackgroundStart(ctx, &daemon.Error{Code: code, Message: err.Error()})
	}
	sigCtx, stop := ctx.opts.signalContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	style := ctx.opts.stdoutStyle(ctx.stdout)
	emit := func(at time.Time, level daemon.Level, event string, fields ...daemon.Field) error {
		cliFields := make([]EventField, len(fields))
		for i, f := range fields {
			cliFields[i] = EventField{Key: f.Key, Value: f.Value}
		}
		return WriteEvent(ctx.stdout, style, at, Level(level), event, cliFields...)
	}
	d, err := daemon.New(daemon.Options{
		DataDir: ctx.dataDir,
		Config:  cfg,
		Runner:  r,
		Out:     ctx.stdout,
		Emit:    emit,
		Now:     ctx.opts.now,
		PID:     os.Getpid(),
	})
	if err != nil {
		return failBackgroundStart(ctx, err)
	}
	if err := d.Start(sigCtx); err != nil {
		return failBackgroundStart(ctx, err)
	}
	if err := state.WriteStartResult(state.StartResultPath(ctx.dataDir), state.StartResult{OK: true}); err != nil {
		stop()
		_ = d.Stop(context.Background())
		return failBackgroundStart(ctx, &daemon.Error{Code: daemon.CodeCleanupFailed,
			Message: fmt.Sprintf("write start result: %v", err)})
	}
	if err := d.Serve(sigCtx); err != nil {
		return renderDaemonError(ctx.stderr, err)
	}
	return 0
}

func failBackgroundStart(ctx commandContext, err error) int {
	code := errorCode(err)
	if code == "" {
		if errors.Is(err, fs.ErrPermission) {
			code = config.CodePermissionDenied
		} else {
			code = daemon.CodeCleanupFailed
		}
	}
	_ = state.WriteStartResult(state.StartResultPath(ctx.dataDir), state.StartResult{
		OK:        false,
		ErrorCode: code,
		Message:   err.Error(),
	})
	return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
}

func renderDaemonError(stderr io.Writer, err error) int {
	code := daemon.ErrorCode(err)
	if code == "" {
		if errors.Is(err, fs.ErrPermission) {
			code = config.CodePermissionDenied
		} else {
			code = daemon.CodeCleanupFailed
		}
	}
	return writeCLIError(stderr, code, err.Error(), configErrorHint(code))
}

func renderReadError(stderr io.Writer, err error, what string) int {
	if errors.Is(err, fs.ErrPermission) {
		return writeCLIError(stderr, config.CodePermissionDenied,
			fmt.Sprintf("cannot read %s: %v", what, err),
			configErrorHint(config.CodePermissionDenied))
	}
	if code := errorCode(err); code != "" {
		return writeCLIError(stderr, code, err.Error(), configErrorHint(code))
	}
	return writeCLIError(stderr, state.CodeInvalidState, err.Error(), configErrorHint(state.CodeInvalidState))
}
