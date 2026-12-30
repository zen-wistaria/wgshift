package cli

import (
	"errors"
	"io/fs"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-020: installers must not replace the running service executable.
// Preserve profile selection, imported configurations and pool state.
func prepareMaintenance(ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	profiles, _, err := config.ListProfiles(ctx.baseDir)
	if err != nil {
		return renderReadError(ctx.stderr, err, "profiles")
	}
	for _, name := range profiles {
		ctx.profile, ctx.profileSelected = name, true
		ctx.dataDir = config.ProfileDataDir(ctx.baseDir, name)
		held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
		if err != nil {
			return renderReadError(ctx.stderr, err, "session lock")
		}
		if held {
			if code := stopCommand(nil, ctx); code != 0 {
				return code
			}
			continue
		}
		if _, err := state.LoadRunSession(state.SessionPath(ctx.dataDir)); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return renderReadError(ctx.stderr, err, "session")
		}
		cfg, err := config.Load(ctx.configPath())
		if err != nil {
			return renderReadError(ctx.stderr, err, "config")
		}
		if code := cleanupStaleSession(ctx, cfg); code != 0 {
			return code
		}
	}
	return 0
}
