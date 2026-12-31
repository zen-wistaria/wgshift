package dnsproxy

import (
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/miekg/dns"
	"wgshift/internal/config"
)

func TestRouteAnswers_FR025(t *testing.T) {
	q := new(dns.Msg).SetQuestion("a.example.", dns.TypeAAAA)
	m := new(dns.Msg).SetReply(q)
	for _, s := range []string{"a.example. 2 IN CNAME cdn.example.", "cdn.example. 40 IN AAAA 2001:db8::1", "cdn.example. 0 IN AAAA 2001:db8::2", "other.example. 1 IN AAAA 2001:db8::3"} {
		rr, err := dns.NewRR(s)
		if err != nil {
			t.Fatal(err)
		}
		m.Answer = append(m.Answer, rr)
	}
	a, err := routeAnswer("a.example", m)
	if err != nil || len(a.IPs) != 2 || a.IPs[netip.MustParseAddr("2001:db8::1")] != 2*time.Second || a.IPs[netip.MustParseAddr("2001:db8::2")] != time.Second {
		t.Fatal(a, err)
	}
	m.Rcode = dns.RcodeServerFailure
	if _, err := routeAnswer("a.example", m); !errors.Is(err, ErrDNSUnavailable) {
		t.Fatal("accepted temporary failure")
	}
	m.Rcode = dns.RcodeNameError
	if a, err := routeAnswer("a.example", m); err != nil || len(a.IPs) != 0 {
		t.Fatal(a, err)
	}
}

func TestWildcardRoutes_FR025(t *testing.T) {
	cfg := config.Config{Features: config.Features{Domains: []string{"*.example.com"}}}
	for _, name := range []string{"www.api.example.com", "example.com", "badexample.com"} {
		cfg.HostMaps = append(cfg.HostMaps, config.HostMap{Host: name, IP: "2001:db8::1"})
	}
	if !cfg.HasDNSRules() {
		t.Fatal("proxy disabled")
	}
	s, err := start("127.0.0.1:0", cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, name := range []string{"example.com", "badexample.com", "www.api.example.com"} {
		q := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeAAAA)
		done := make(chan *dns.Msg, 1)
		go func() { m, _, _ := new(dns.Client).Exchange(q, s.addr); done <- m }()
		if name == "www.api.example.com" {
			select {
			case req := <-s.RouteRequests():
				if req.Answer.Name != name || !req.Answer.Local || len(req.Answer.IPs) != 1 {
					t.Fatal(req)
				}
				req.Ready <- false
			case <-done:
				t.Fatal("sent response before route installation")
			case <-time.After(3 * time.Second):
				t.Fatal("route missing")
			}
		}
		m := <-done
		if m == nil || name == "www.api.example.com" && m.Rcode != dns.RcodeServerFailure || name != "www.api.example.com" && len(m.Answer) != 1 {
			t.Fatal(name, m)
		}
	}
}
