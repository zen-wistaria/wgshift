package dnsproxy

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// FR-032: use the same DNS/DoH transport and rotating source as the session.
// The effective answer must traverse the real listener (cache and routes).
type Result struct{ Type, Upstream, Effective, Rule string }

func (s *Server) Inspect(ctx context.Context, host string) []Result {
	r := *s.rules
	r.ctx = ctx
	var rows []Result
	for _, kind := range []uint16{dns.TypeA, dns.TypeAAAA} {
		req := new(dns.Msg).SetQuestion(dns.Fqdn(host), kind)
		rule := "forward"
		if kind == dns.TypeA && r.blocks(host) {
			rule = "blocked"
		} else if slices.ContainsFunc(r.answers[host], func(ip netip.Addr) bool { return ip.Is4() == (kind == dns.TypeA) }) {
			rule = "mapped"
		}
		raw := r.forward(req, "udp")
		msg, _, _ := (&dns.Client{Net: "tcp", Timeout: 5 * time.Second}).ExchangeContext(ctx, req, s.addr)
		rows = append(rows, Result{dns.TypeToString[kind], answerText(raw, kind), answerText(msg, kind), rule})
	}
	return rows
}
func answerText(msg *dns.Msg, kind uint16) string {
	if msg == nil {
		return "unavailable"
	}
	if msg.Rcode != dns.RcodeSuccess {
		return dns.RcodeToString[msg.Rcode]
	}
	var ips []string
	for _, rr := range msg.Answer {
		if rr.Header().Rrtype != kind {
			continue
		}
		switch v := rr.(type) {
		case *dns.A:
			ips = append(ips, v.A.String())
		case *dns.AAAA:
			ips = append(ips, v.AAAA.String())
		}
	}
	if len(ips) == 0 {
		return "NODATA"
	}
	return strings.Join(ips, ", ")
}
