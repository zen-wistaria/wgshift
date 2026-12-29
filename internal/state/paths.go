package state

import "path/filepath"

// File and directory names inside the data directory (E-03, E-04, E-05).
// The data directory itself is chosen by the caller; this package never
// hardcodes an OS data directory.
const (
	StateFileName           = "state.json"
	SessionFileName         = "session.json"
	LockFileName            = "run.lock"
	ControlDirName          = "control"
	ControlRequestFileName  = "request.json"
	ControlResponseFileName = "response.json"
	LogFileName             = "daemon.log"
)

// StatePath returns the state.json path under dataDir.
func StatePath(dataDir string) string { return filepath.Join(dataDir, StateFileName) }

// SessionPath returns the RunSession path under dataDir.
func SessionPath(dataDir string) string { return filepath.Join(dataDir, SessionFileName) }

// LockPath returns the session lock path under dataDir.
func LockPath(dataDir string) string { return filepath.Join(dataDir, LockFileName) }

// ControlRequestPath returns control/request.json under dataDir (FR-008).
func ControlRequestPath(dataDir string) string {
	return filepath.Join(dataDir, ControlDirName, ControlRequestFileName)
}

// ControlResponsePath returns control/response.json under dataDir (FR-008).
func ControlResponsePath(dataDir string) string {
	return filepath.Join(dataDir, ControlDirName, ControlResponseFileName)
}

// LogPath returns the background daemon event log path under dataDir (FR-015).
func LogPath(dataDir string) string { return filepath.Join(dataDir, LogFileName) }
