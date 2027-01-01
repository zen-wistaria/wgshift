package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
	"wgshift/internal/state"
)

func diagnosticHost(args []string, sub string) string {
	if len(args) != 2 || args[0] != sub {
		return ""
	}
	host := strings.ToLower(strings.TrimSuffix(args[1], "."))
	if !config.ValidDomain(host) {
		return ""
	}
	return host
}

// FR-032. A stopped proxy must never be confused with another profile's listener.
func lookupCommand(c commandContext, cfg config.Config, args []string) int {
	host := diagnosticHost(args, "lookup")
	if host == "" {
		return writeCLIError(c.stderr, config.CodeInvalidHost, "expected dns lookup <domain>", "see wgshift dns lookup --help")
	}
	fail := func(err error) int { return renderReadError(c.stderr, err, "DNS report") }
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	if err != nil {
		return fail(err)
	}
	fmt.Fprintln(c.stdout, "Domain:", host)
	if !held || !cfg.HasDNSRules() {
		fmt.Fprintln(c.stdout, "Proxy inactive. System DNS only.")
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host+".")
		if err != nil {
			return writeCLIError(c.stderr, "domain_lookup_failed", "system lookup failed", "check the system resolver")
		}
		for _, ip := range ips {
			kind := "AAAA"
			if ip.Unmap().Is4() {
				kind = "A"
			}
			fmt.Fprintln(c.stdout, kind, ip)
		}
		return 0
	}
	req, err := state.NewLookupRequest(c.now())
	if err != nil {
		return fail(err)
	}
	dir := state.RulesDir(c.dataDir, req.ID)
	if err := os.Mkdir(dir, 0700); err != nil {
		return fail(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "host"), []byte(host), 0600); err != nil {
		return fail(err)
	}
	if code := exchangeControl(c, req, "compare DNS answers"); code != 0 {
		return code
	}
	data, err := os.ReadFile(filepath.Join(dir, "answers"))
	if err != nil {
		return fail(err)
	}
	var rows []dnsproxy.Result
	if err := json.Unmarshal(data, &rows); err != nil {
		return fail(err)
	}
	code := 0
	for _, row := range rows {
		fmt.Fprintf(c.stdout, "\n%s (%s)\n  upstream   %s\n  proxy      %s\n", row.Type, row.Rule, row.Upstream, row.Effective)
		for _, value := range []string{row.Upstream, row.Effective} {
			if value == "SERVFAIL" || value == "unavailable" || value == "REFUSED" {
				code = 1
			}
		}
	}
	return code
}
