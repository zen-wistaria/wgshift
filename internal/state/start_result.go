package state

import "path/filepath"

const startResultFileName = "start.result"

// StartResult is the short-lived handshake written by the background daemon
// child before the start command returns (FR-015).
type StartResult struct {
	OK        bool   `json:"ok"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

// StartResultPath returns the start handshake path under dataDir (FR-015).
func StartResultPath(dataDir string) string {
	return filepath.Join(dataDir, startResultFileName)
}

// WriteStartResult writes the start handshake atomically.
func WriteStartResult(path string, result StartResult) error {
	return writeJSONAtomic(path, result)
}

// ReadStartResult reads the start handshake; missing files preserve fs.ErrNotExist.
func ReadStartResult(path string) (StartResult, error) {
	var result StartResult
	if err := readJSONFile(path, &result); err != nil {
		return StartResult{}, err
	}
	return result, nil
}
