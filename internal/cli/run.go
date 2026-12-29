package cli

// T-007 / FR-003..FR-006 / API-06: `run` foreground session wiring.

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

	"wg-out-change/internal/config"
	"wg-out-change/internal/daemon"
	"wg-out-change/internal/pool"
	"wg-out-change/internal/state"
)

func runSessionCommand(args []string, ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`perintah "run" tidak menerima argumen`)
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.PoolPrefixLen, cfg.LoopbackPrefixLen)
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
			fmt.Sprintf("periksa interface %s: %v", cfg.Interface, err),
			configErrorHint(code))
	}
	if !exists {
		return writeCLIError(ctx.stderr, daemon.CodeInterfaceMissing,
			fmt.Sprintf("interface %s tidak ditemukan", cfg.Interface),
			configErrorHint(daemon.CodeInterfaceMissing))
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
	err = daemon.Run(sigCtx, daemon.Options{
		DataDir: ctx.dataDir,
		Config:  cfg,
		Runner:  r,
		Out:     ctx.stdout,
		Emit:    emit,
		Now:     ctx.opts.now,
		PID:     os.Getpid(),
	})
	if err != nil {
		return renderDaemonError(ctx.stderr, err)
	}
	return 0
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
			fmt.Sprintf("tidak dapat membaca %s: %v", what, err),
			configErrorHint(config.CodePermissionDenied))
	}
	if code := errorCode(err); code != "" {
		return writeCLIError(stderr, code, err.Error(), configErrorHint(code))
	}
	return writeCLIError(stderr, state.CodeInvalidState, err.Error(), configErrorHint(state.CodeInvalidState))
}
