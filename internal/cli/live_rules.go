package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-029. Only these commands may edit the four live lists. Other settings
// (including WireGuard import) retain their normal session lock checks.
func liveRuleEdit(args []string) bool {
	if len(args) < 2 {
		return false
	}
	switch args[0] {
	case "route", "domain", "map", "block":
		return args[1] == "add" || args[1] == "remove" || args[1] == "clear"
	case "unset":
		return len(args) == 2 && strings.TrimPrefix(args[1], "--") == "domains"
	case "set":
		return len(args) == 2 && strings.HasPrefix(args[1], "--domains=") || len(args) == 3 && args[1] == "--domains"
	}
	return false
}

func runConfig(args []string, c commandContext) int {
	current, err := lockProfileSwitch(args, c)
	if err != nil {
		return renderCommandError(c.stderr, err, "")
	}
	if current != nil {
		defer current.Release()
	}
	if !liveRuleEdit(args) || !c.profileSelected || !c.opts.isAdmin() {
		return editConfig(args, c)
	}
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	if err != nil {
		return renderReadError(c.stderr, err, "session lock")
	}
	if !held {
		return editConfig(args, c)
	}
	session, err := state.LoadRunSession(state.SessionPath(c.dataDir))
	if err != nil || session.State != state.SessionRunning {
		return writeCLIError(c.stderr, state.CodeRunActive, "session is not ready for rule changes", "check wgshift status")
	}
	lock := state.NewLock(filepath.Join(c.dataDir, "rules.lock"))
	if err := lock.Acquire(); err != nil {
		return renderCommandError(c.stderr, err, "wait for the current rule change")
	}
	defer lock.Release()
	return applyLiveRules(args, c)
}

func applyLiveRules(args []string, c commandContext) int {
	fail := func(err error) int { return renderCommandError(c.stderr, err, "check wgshift status") }
	req, err := state.NewRulesRequest(c.now())
	if err != nil {
		return fail(err)
	}
	cfg, err := config.Load(c.configPath())
	if err != nil {
		return fail(err)
	}
	// Reuse the offline validation and editing path in a private directory.
	// No WireGuard key or private probe URL is copied to the control channel.
	stage := c
	stage.dataDir = state.RulesDir(c.dataDir, req.ID)
	stage.baseDir = stage.dataDir
	stage.stdout = io.Discard
	if err := os.Mkdir(stage.dataDir, 0700); err != nil {
		return fail(err)
	}
	defer os.RemoveAll(stage.dataDir)
	cfg.WireGuardConfig = ""
	cfg.Features = config.Features{Domains: cfg.Features.Domains}
	if err := config.Save(stage.configPath(), cfg); err != nil {
		return fail(err)
	}
	if code := editConfig(args, stage); code != 0 {
		return code
	}
	if code := exchangeControl(c, req, "apply rules to the running session"); code != 0 {
		return code
	}
	fmt.Fprintln(c.stdout, "Applied rules to running profile:", c.profile)
	return 0
}

func exchangeControl(c commandContext, req state.ControlMessage, action string) int {
	fail := func(err error) int { return renderReadError(c.stderr, err, "control") }
	reqPath, respPath := state.ControlRequestPath(c.dataDir), state.ControlResponsePath(c.dataDir)
	if _, err := os.Stat(reqPath); !os.IsNotExist(err) {
		return writeCLIError(c.stderr, "rotate_in_progress", "a control request is pending", "retry after it completes")
	}
	if err := state.WriteControlRequest(reqPath, req); err != nil {
		return fail(err)
	}
	deadline := time.Now().Add(c.opts.startTimeout)
	for time.Now().Before(deadline) {
		resp, ready, err := readControlResponse(respPath, req.ID)
		if err != nil {
			return fail(err)
		}
		if ready {
			_ = os.Remove(respPath)
			if resp.OK == nil || !*resp.OK {
				return writeCLIError(c.stderr, resp.ErrorCode, "could not "+action, configErrorHint(resp.ErrorCode))
			}
			return 0
		}
		time.Sleep(c.opts.rotatePoll)
	}
	if pending, err := state.ReadControlRequest(reqPath); err == nil && pending.ID == req.ID {
		_ = os.Remove(reqPath)
	}
	return writeCLIError(c.stderr, codeTimeout, "no response to request to "+action, "check wgshift status and the daemon version")
}
