package cli

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"
	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

// FR-022: no external probe unless explicitly selected.
func doctor(c commandContext, cfg config.Config, args []string) int {
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	host := flags.String("host", "", "")
	public := flags.Bool("public", false, "")
	if err := parseFlags(flags, args); err != nil || *host != "" && !config.ValidDomain(*host) {
		return writeCLIError(c.stderr, "invalid_config", "expected doctor [--host domain] [--public]", "")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	code := 0
	report := func(ok bool, name, detail string) {
		label := "OK"
		if !ok {
			label = "ERR"
			code = 1
		}
		fmt.Fprintf(c.stdout, "%-5s %-16s %s\n", label, name, detail)
	}
	report(cfg.RequireWireGuard() == nil, "WireGuard", cfg.Interface)
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	session, e := state.LoadRunSession(state.SessionPath(c.dataDir))
	if !held || err != nil || e != nil || session.ActiveAddress == nil || session.State != state.SessionRunning {
		report(false, "session", "not running")
		return 1
	}
	report(true, "session", "running")
	addr, _ := netip.ParsePrefix(*session.ActiveAddress)
	endpoint := ""
	if *public {
		endpoint = cfg.Features.Probe
		if endpoint == "" {
			endpoint = "https://api6.ipify.org"
		}
	}
	for _, check := range runner.Health(ctx, cfg, addr.Addr(), endpoint) {
		if check.Name == "handshake" && check.Detail == "none yet" && !check.Failed {
			fmt.Fprintln(c.stdout, "WARN  handshake        none yet")
			continue
		}
		report(!check.Failed, check.Name, check.Detail)
	}
	if *host != "" {
		for _, family := range []string{"ip4", "ip6"} {
			ips, err := net.DefaultResolver.LookupNetIP(ctx, family, *host+".")
			label := "AAAA"
			if family == "ip4" {
				label = "A"
			}
			var values []string
			for _, ip := range ips {
				values = append(values, ip.String())
			}
			blocked := false
			for _, rule := range cfg.BlockedHosts {
				if *host == rule || strings.HasPrefix(rule, "*.") && strings.HasSuffix(*host, rule[1:]) {
					blocked = true
				}
			}
			if family == "ip4" && blocked {
				dnsErr, ok := err.(*net.DNSError)
				report(len(ips) == 0 && ok && dnsErr.IsNotFound, "A block", *host)
				continue
			}
			if err != nil {
				report(false, label, "no answer")
				continue
			}
			report(len(values) > 0, label, strings.Join(values, ", "))
		}
	}
	return code
}
