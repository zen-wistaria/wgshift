package cli

// T-102 / FR-008 / API-07: manual rotation client over the control channel.

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

const codeTimeout = "timeout"

func rotateCommand(args []string, ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	flags := flag.NewFlagSet("rotate", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "rotate" accepts no arguments`)
	}
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
	if err != nil {
		return renderReadError(ctx.stderr, err, "session lock")
	}
	if !held {
		return writeCLIError(ctx.stderr, daemon.CodeNotRunning,
			"no active session", configErrorHint(daemon.CodeNotRunning))
	}
	reqPath := state.ControlRequestPath(ctx.dataDir)
	respPath := state.ControlResponsePath(ctx.dataDir)
	if _, err := os.Stat(reqPath); err == nil {
		return writeCLIError(ctx.stderr, daemon.CodeRotateInProgress,
			"another rotate request is still being processed", configErrorHint(daemon.CodeRotateInProgress))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return renderReadError(ctx.stderr, err, "control request")
	}
	req, err := state.NewControlRequest(ctx.now())
	if err != nil {
		return writeCLIError(ctx.stderr, "cleanup_failed", err.Error(), configErrorHint("cleanup_failed"))
	}
	if err := state.WriteControlRequest(reqPath, req); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("cannot write control request: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		code := errorCode(err)
		if code == "" {
			code = "cleanup_failed"
		}
		return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
	}
	defer func() { _ = state.CleanupControl(reqPath, respPath) }()

	style := ctx.opts.stdoutStyle(ctx.stdout)
	if err := WriteRotateWait(ctx.stdout, style); err != nil {
		return 1
	}
	deadline := time.Now().Add(ctx.opts.rotateTimeout)
	for {
		resp, ready, err := readControlResponse(respPath, req.ID)
		if err != nil {
			return renderReadError(ctx.stderr, err, "control response")
		}
		if ready {
			return handleRotateResponse(ctx, resp)
		}
		now := time.Now()
		if !now.Before(deadline) {
			return writeCLIError(ctx.stderr, codeTimeout,
				fmt.Sprintf("no rotate response within %s", formatRotateTimeout(ctx.opts.rotateTimeout)),
				configErrorHint(codeTimeout))
		}
		wait := ctx.opts.rotatePoll
		if remaining := deadline.Sub(now); remaining < wait {
			wait = remaining
		}
		time.Sleep(wait)
	}
}

func readControlResponse(respPath, requestID string) (state.ControlMessage, bool, error) {
	resp, err := state.ReadControlResponse(respPath)
	if err != nil {
		// Missing, stale, or transiently busy (Windows) files are retried
		// until the deadline; only permission failures abort immediately.
		if errors.Is(err, fs.ErrPermission) {
			return state.ControlMessage{}, false, err
		}
		return state.ControlMessage{}, false, nil
	}
	if err := state.MatchControlID(requestID, resp); err != nil {
		// Stale response from an earlier request.
		return state.ControlMessage{}, false, nil
	}
	return resp, true, nil
}

func handleRotateResponse(ctx commandContext, resp state.ControlMessage) int {
	if resp.OK == nil || !*resp.OK {
		code := resp.ErrorCode
		if code == "" {
			code = state.CodeInvalidControl
		}
		return writeCLIError(ctx.stderr, code, rotateFailureMessage(code), configErrorHint(code))
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	var next uint64
	ps, err := state.LoadPoolStateFor(ctx.statePath(), p)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return renderReadError(ctx.stderr, err, "state")
		}
	} else {
		next = ps.NextIndex
	}
	if err := WriteRotateResult(ctx.stdout, resp.ActiveAddress, int(next), int(p.Size()), next); err != nil {
		return 1
	}
	return 0
}

func rotateFailureMessage(code string) string {
	switch code {
	case pool.CodePoolExhausted:
		return "all pool subnets are already used"
	case daemon.CodeNotRunning:
		return "no active session"
	case daemon.CodeShuttingDown:
		return "session is shutting down"
	case daemon.CodeRotateInProgress:
		return "another rotate request is still being processed"
	case config.CodePermissionDenied:
		return "rotate request denied: insufficient privileges"
	default:
		return fmt.Sprintf("rotate request failed: %s", code)
	}
}

func formatRotateTimeout(d time.Duration) string {
	return d.String()
}
