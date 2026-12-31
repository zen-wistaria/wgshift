package dnsproxy

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// ErrDNSUnavailable identifies transient upstream failures, including
// transport errors returned as SERVFAIL by the proxy.
var ErrDNSUnavailable = errors.New("DNS upstream unavailable")

// FR-025: a response must not reach a client before the daemon has
// installed all of its target routes. Ready is buffered for canceled clients.
type RouteAnswer struct {
	Name  string
	IPs   map[netip.Addr]time.Duration
	Local bool
}

type RouteRequest struct {
	Answer RouteAnswer
	Ready  chan bool
}

func (s *Server) RouteRequests() <-chan RouteRequest { return s.rules.requests }

// LookupRoute bypasses both DNS caches and the system resolver, which can
// point back to this proxy. It uses the profile's existing DNS/DoH transport.
func (s *Server) LookupRoute(ctx context.Context, name string) (RouteAnswer, error) {
	r := *s.rules
	r.ctx = ctx
	q := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeAAAA)
	return routeAnswer(name, r.forward(q, "udp"))
}

func (r rules) route(name string, msg *dns.Msg, local bool) bool {
	a, err := routeAnswer(name, msg)
	if err != nil {
		return false
	}
	a.Local = local
	req := RouteRequest{Answer: a, Ready: make(chan bool, 1)}
	ctx, cancel := context.WithTimeout(r.ctx, 5*time.Second)
	defer cancel()
	select {
	case r.requests <- req:
	case <-ctx.Done():
		return false
	}
	select {
	case ok := <-req.Ready:
		return ok
	case <-ctx.Done():
		return false
	}
}

// Follow only the queried name's CNAME chain. Unrelated records (including
// additional-section glue) cannot create OS routes.
func routeAnswer(name string, msg *dns.Msg) (RouteAnswer, error) {
	a := RouteAnswer{Name: name, IPs: make(map[netip.Addr]time.Duration)}
	if msg.Rcode == dns.RcodeServerFailure {
		return a, ErrDNSUnavailable
	}
	if !msg.Response || msg.Truncated || (msg.Rcode != dns.RcodeSuccess && msg.Rcode != dns.RcodeNameError) {
		return a, errors.New("incomplete DNS response")
	}
	if msg.Rcode == dns.RcodeNameError {
		return a, nil
	}
	owner := dns.Fqdn(name)
	ttl := ^uint32(0)
	for depth := 0; ; depth++ {
		if depth > 16 {
			return a, errors.New("invalid DNS alias chain")
		}
		var next string
		for _, rr := range msg.Answer {
			c, ok := rr.(*dns.CNAME)
			if ok && c.Hdr.Class == dns.ClassINET && strings.EqualFold(c.Hdr.Name, owner) {
				next = c.Target
				ttl = min(ttl, c.Hdr.Ttl)
				break
			}
		}
		if next == "" {
			break
		}
		owner = next
	}
	for _, rr := range msg.Answer {
		v, ok := rr.(*dns.AAAA)
		if !ok || v.Hdr.Class != dns.ClassINET || !strings.EqualFold(v.Hdr.Name, owner) {
			continue
		}
		ip, ok := netip.AddrFromSlice(v.AAAA)
		if !ok || !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() {
			return a, errors.New("invalid IPv6 route target")
		}
		lifetime := time.Duration(max(1, min(ttl, v.Hdr.Ttl))) * time.Second
		if old, ok := a.IPs[ip]; !ok || lifetime < old {
			a.IPs[ip] = lifetime
		}
	}
	return a, nil
}
