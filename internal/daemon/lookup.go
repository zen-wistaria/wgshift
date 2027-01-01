package daemon

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
	"wgshift/internal/state"
)

// FR-032: never wait for proxy DNS while holding the domain worker lock.
func (d *Daemon) inspectDNS(ctx context.Context, id string) error {
	dir := state.RulesDir(d.dataDir, id)
	name, err := os.ReadFile(filepath.Join(dir, "host"))
	if err != nil || !config.ValidDomain(string(name)) {
		return &Error{Code: config.CodeInvalidHost, Message: "invalid diagnostic host"}
	}
	d.mu.Lock()
	proxy, ok := d.dnsProxy.(interface {
		Inspect(context.Context, string) []dnsproxy.Result
	})
	d.mu.Unlock()
	if !ok {
		return &Error{Code: CodeNotRunning, Message: "no active DNS proxy"}
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	data, err := json.Marshal(proxy.Inspect(ctx, string(name)))
	if err != nil {
		return err
	}
	// Creation fails if the requester has already cleaned up on timeout.
	f, err := os.OpenFile(filepath.Join(dir, "answers"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
