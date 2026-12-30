package cli

// FR-015 / API-14: stop the background session over the control channel.

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/state"
)

func stopCommand(args []string, ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	flags := flag.NewFlagSet("stop", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "stop" accepts no arguments`)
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
	req, err := state.NewStopRequest(ctx.now())
	if err != nil {
		return writeCLIError(ctx.stderr, daemon.CodeCleanupFailed, err.Error(),
			configErrorHint(daemon.CodeCleanupFailed))
	}
	if err := state.WriteControlRequest(reqPath, req); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("cannot write control request: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		code := errorCode(err)
		if code == "" {
			code = daemon.CodeCleanupFailed
		}
		return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
	}
	defer func() { _ = state.CleanupControl(reqPath, respPath) }()

	deadline := time.Now().Add(ctx.opts.stopTimeout)
	for {
		resp, ready, err := readControlResponse(respPath, req.ID)
		if err != nil {
			return renderReadError(ctx.stderr, err, "control response")
		}
		if ready {
			return handleStopResponse(ctx, resp)
		}
		now := time.Now()
		if !now.Before(deadline) {
			return writeCLIError(ctx.stderr, codeTimeout,
				fmt.Sprintf("no stop response within %s", ctx.opts.stopTimeout),
				configErrorHint(codeTimeout))
		}
		wait := ctx.opts.rotatePoll
		if remaining := deadline.Sub(now); remaining < wait {
			wait = remaining
		}
		time.Sleep(wait)
	}
}

func handleStopResponse(ctx commandContext, resp state.ControlMessage) int {
	if resp.OK == nil || !*resp.OK {
		code := resp.ErrorCode
		if code == "" {
			code = state.CodeInvalidControl
		}
		return writeCLIError(ctx.stderr, code, stopFailureMessage(code), configErrorHint(code))
	}
	if _, err := fmt.Fprintln(ctx.stdout, "Session stopped"); err != nil {
		return 1
	}
	return 0
}

func stopFailureMessage(code string) string {
	switch code {
	case daemon.CodeNotRunning:
		return "no active session"
	case daemon.CodeShuttingDown:
		return "session is shutting down"
	case daemon.CodeCleanupFailed:
		return "cleanup failed while stopping the session"
	default:
		return fmt.Sprintf("stop request failed: %s", code)
	}
}
