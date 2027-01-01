package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// FR-031. Keep the bounded control envelope separate from the requested
// snapshot. Only the caller creates the private directory for that ID.
const ActionRoutes = "routes"

type DomainRoute struct{ Name, IP, Expires, Refresh, Status string }

func NewRoutesRequest(now time.Time) (ControlMessage, error) {
	return newControlRequest(ActionRoutes, now)
}
func WriteRoutes(dir string, rows []DomainRoute) error {
	f, err := os.OpenFile(filepath.Join(dir, "routes.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err = json.NewEncoder(f).Encode(rows); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
func ReadRoutes(dir string) ([]DomainRoute, error) {
	f, err := os.Open(filepath.Join(dir, "routes.json"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []DomainRoute
	err = json.NewDecoder(f).Decode(&rows)
	return rows, err
}
