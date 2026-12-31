// Package dnsproxy implements the session-local DNS rules (FR-012, FR-019).
package dnsproxy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"

	"wgshift/internal/config"
)

// Loopback avoids the common 127.0.0.1 and systemd-resolved stub addresses.
const Loopback = config.DNSLoopback

type Server struct {
	rules    *rules
	addr     string
	udp, tcp *dns.Server
	cancel   context.CancelFunc
}

// FR-025: handlers and scheduled lookups copy rules, sharing a rotating source.
type tunnelSource struct {
	ip     atomic.Pointer[netip.Addr]
	routes []netip.Prefix
}

func (s *Server) SetSource(ip netip.Addr) {
	s.rules.source.ip.Store(&ip)
	if s.rules.client != nil {
		s.rules.client.CloseIdleConnections()
	}
}

func (r rules) dialer(network, server string) *net.Dialer {
	if r.source == nil {
		return nil
	}
	src := r.source.ip.Load()
	dst, err := netip.ParseAddrPort(server)
	if src == nil || err != nil || !dst.Addr().Is6() {
		return nil
	}
	for _, route := range r.source.routes {
		if route.Contains(dst.Addr()) {
			if network == "udp" {
				return &net.Dialer{LocalAddr: &net.UDPAddr{IP: src.AsSlice()}}
			}
			return &net.Dialer{LocalAddr: &net.TCPAddr{IP: src.AsSlice()}}
		}
	}
	return nil
}

type rules struct {
	source   *tunnelSource
	domains  map[string]bool
	requests chan RouteRequest
	cache    *answerCache
	doh      string
	client   *http.Client
	ctx      context.Context
	blocked  map[string]bool
	answers  map[string][]netip.Addr
	upstream []string
}

// Start binds both transports before the OS resolver is redirected.
func Start(cfg config.Config, servers []netip.Addr) (*Server, error) {
	var upstream []string
	for _, a := range servers {
		a = a.Unmap()
		if !a.IsValid() || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() {
			continue
		}
		upstream = append(upstream, netip.AddrPortFrom(a, 53).String())
	}
	if len(upstream) == 0 && cfg.Features.DoH == "" {
		return nil, errors.New("no usable DNS upstream; set DNS in the WireGuard file")
	}
	return start(Loopback+":53", cfg, upstream)
}

func start(addr string, cfg config.Config, servers []string) (*Server, error) {
	ctx, cancel := context.WithCancel(context.Background())
	r := rules{ctx: ctx, blocked: make(map[string]bool), answers: make(map[string][]netip.Addr), upstream: servers}
	r.source = &tunnelSource{}
	for _, route := range cfg.Routes {
		if p, err := netip.ParsePrefix(route.Dst); err == nil {
			r.source.routes = append(r.source.routes, p)
		}
	}
	for _, dst := range cfg.Features.Protect {
		if p, err := netip.ParsePrefix(dst); err == nil {
			r.source.routes = append(r.source.routes, p)
		}
	}
	if len(cfg.Features.Domains) > 0 {
		r.domains = make(map[string]bool)
		r.requests = make(chan RouteRequest)
		for _, pattern := range cfg.Features.Domains {
			r.domains[pattern] = true
		}
	}
	if cfg.Features.Cache {
		r.cache = &answerCache{entries: make(map[dns.Question]cached)}
	}
	if cfg.Features.DoH != "" {
		r.doh = cfg.Features.DoH
		transport := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := r.dialer(network, address)
			if d == nil {
				d = &net.Dialer{}
			}
			return d.DialContext(ctx, network, address)
		}}
		r.client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	for _, h := range cfg.BlockedHosts {
		r.blocked[h] = true
	}
	for _, m := range cfg.HostMaps {
		ip, err := netip.ParseAddr(m.IP)
		if err != nil {
			cancel()
			return nil, err
		}
		r.answers[m.Host] = append(r.answers[m.Host], ip)
	}
	s, err := listen(addr, r)
	if err != nil {
		cancel()
		return nil, err
	}
	s.cancel = cancel
	s.rules = &r
	return s, nil
}

func listen(addr string, h dns.Handler) (*Server, error) {
	tcp, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, err
	}
	udp, err := net.ListenPacket("udp4", tcp.Addr().String())
	if err != nil {
		tcp.Close()
		return nil, err
	}
	s := &Server{addr: tcp.Addr().String(), udp: &dns.Server{PacketConn: udp, Handler: h, UDPSize: 4096}, tcp: &dns.Server{Listener: tcp, Handler: h}}
	for _, srv := range []*dns.Server{s.udp, s.tcp} {
		ready := make(chan struct{})
		failed := make(chan error, 1)
		srv.NotifyStartedFunc = func() { close(ready) }
		go func() { failed <- srv.ActivateAndServe() }()
		select {
		case <-ready:
		case err := <-failed:
			tcp.Close()
			udp.Close()
			return nil, err
		}
	}
	return s, nil
}

func (s *Server) Close() error {
	if s.cancel != nil {
		s.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return errors.Join(s.udp.ShutdownContext(ctx), s.tcp.ShutdownContext(ctx))
}

func (r rules) ServeDNS(w dns.ResponseWriter, req *dns.Msg) {
	if len(req.Question) != 1 || req.Opcode != dns.OpcodeQuery {
		_ = w.WriteMsg(new(dns.Msg).SetRcode(req, dns.RcodeFormatError))
		return
	}
	q := req.Question[0]
	if q.Qclass != dns.ClassINET || q.Qtype == dns.TypeAXFR || q.Qtype == dns.TypeIXFR {
		_ = w.WriteMsg(new(dns.Msg).SetRcode(req, dns.RcodeRefused))
		return
	}
	name := strings.ToLower(strings.TrimSuffix(q.Name, "."))
	msg := new(dns.Msg).SetReply(req)
	msg.RecursionAvailable = true
	if q.Qtype != dns.TypeA || !r.blocks(name) {
		for _, ip := range r.answers[name] {
			hdr := dns.RR_Header{Name: q.Name, Rrtype: q.Qtype, Class: dns.ClassINET, Ttl: 0}
			switch {
			case q.Qtype == dns.TypeA && ip.Is4():
				msg.Answer = append(msg.Answer, &dns.A{Hdr: hdr, A: ip.AsSlice()})
			case q.Qtype == dns.TypeAAAA && ip.Is6():
				msg.Answer = append(msg.Answer, &dns.AAAA{Hdr: hdr, AAAA: ip.AsSlice()})
			}
		}
		local := len(msg.Answer) > 0
		if !local {
			msg = r.resolve(req, w.RemoteAddr().Network())
		}
		if q.Qtype == dns.TypeAAAA && r.requests != nil && matches(r.domains, name) && config.ValidDomain(name) && !r.route(name, msg, local) {
			msg = new(dns.Msg).SetRcode(req, dns.RcodeServerFailure)
		}
	}
	// A blocked A query deliberately returns NOERROR without answers, never
	// NXDOMAIN, so resolvers can still ask for AAAA.
	if w.RemoteAddr().Network() == "udp" {
		size := dns.MinMsgSize
		if edns := req.IsEdns0(); edns != nil {
			size = min(4096, int(edns.UDPSize()))
		}
		msg.Truncate(size)
	}
	_ = w.WriteMsg(msg)
}

func (r rules) forward(req *dns.Msg, network string) *dns.Msg {
	ctx, cancel := context.WithTimeout(r.ctx, 4*time.Second)
	defer cancel()
	if r.doh != "" {
		return r.https(ctx, req)
	}
	for _, server := range r.upstream {
		if ctx.Err() != nil {
			break
		}
		c := dns.Client{Net: network, Dialer: r.dialer(network, server), Timeout: 1500 * time.Millisecond, UDPSize: 4096}
		resp, _, err := c.ExchangeContext(ctx, req, server)
		if err == nil && resp.Truncated && network == "udp" {
			c.Net = "tcp"
			c.Dialer = r.dialer(c.Net, server)
			resp, _, err = c.ExchangeContext(ctx, req, server)
		}
		if err != nil || len(resp.Question) != 1 || resp.Rcode == dns.RcodeServerFailure {
			continue
		}
		q := resp.Question[0]
		want := req.Question[0]
		if q.Qtype == want.Qtype && q.Qclass == want.Qclass && strings.EqualFold(q.Name, want.Name) {
			return resp
		}
	}
	return new(dns.Msg).SetRcode(req, dns.RcodeServerFailure)
}
