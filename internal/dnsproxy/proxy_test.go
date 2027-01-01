package dnsproxy

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"wgshift/internal/config"
)

func TestRules_FR012_FR019(t *testing.T) {
	upstream := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		msg := new(dns.Msg).SetReply(r)
		q := r.Question[0]
		if strings.HasPrefix(q.Name, "large.") && w.RemoteAddr().Network() == "udp" {
			msg.Truncated = true
		} else {
			addr := "A 192.0.2.42"
			if q.Qtype == dns.TypeAAAA {
				addr = "AAAA 2001:db8::42"
			}
			rr, err := dns.NewRR(q.Name + " 60 IN " + addr)
			if err != nil {
				t.Error(err)
				return
			}
			msg.Answer = []dns.RR{rr}
		}
		_ = w.WriteMsg(msg)
	})
	fake, err := listen("127.0.0.1:0", upstream)
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	cfg := config.Config{BlockedHosts: []string{"fb.com", "both.example"}, HostMaps: []config.HostMap{
		{Host: "app.example", IP: "2001:db8::1"}, {Host: "app.example", IP: "192.0.2.1"},
		{Host: "both.example", IP: "192.0.2.2"}, {Host: "both.example", IP: "2001:db8::2"},
		{Host: "v6.example", IP: "2001:db8::3"},
	}}
	proxy, err := start("127.0.0.1:0", cfg, []string{fake.addr})
	if err != nil {
		t.Fatal(err)
	}
	// FR-032: raw results bypass mapping and blocking, effective results use the live proxy.
	report := proxy.Inspect(t.Context(), "both.example")
	if len(report) != 2 || report[0].Upstream != "192.0.2.42" || report[0].Effective != "NODATA" || report[0].Rule != "blocked" || report[1].Effective != "2001:db8::2" || report[1].Rule != "mapped" {
		t.Fatal(report)
	}
	for _, proto := range []string{"udp", "tcp"} {
		for _, tc := range []struct {
			name string
			q    uint16
			want string
		}{
			{"Fb.CoM.", dns.TypeA, ""}, {"fb.com.", dns.TypeAAAA, "2001:db8::42"},
			{"www.fb.com.", dns.TypeA, "192.0.2.42"}, {"unrelated.com.", dns.TypeA, "192.0.2.42"},
			{"large.example.", dns.TypeA, "192.0.2.42"}, {"app.example.", dns.TypeA, "192.0.2.1"},
			{"app.example.", dns.TypeAAAA, "2001:db8::1"}, {"both.example.", dns.TypeA, ""},
			{"both.example.", dns.TypeAAAA, "2001:db8::2"}, {"v6.example.", dns.TypeA, "192.0.2.42"},
		} {
			q := new(dns.Msg).SetQuestion(tc.name, tc.q)
			c := dns.Client{Net: proto, Timeout: time.Second}
			m, _, err := c.ExchangeContext(t.Context(), q, proxy.addr)
			if err != nil || m.Rcode != dns.RcodeSuccess || m.Id != q.Id {
				t.Fatalf("%s %v: %v %v", proto, tc, m, err)
			}
			if tc.want == "" && len(m.Answer) != 0 || tc.want != "" && (len(m.Answer) != 1 || !strings.HasSuffix(m.Answer[0].String(), "\t"+tc.want)) {
				t.Errorf("%s %+v: %v", proto, tc, m.Answer)
			}
		}
	}
	if err := proxy.Close(); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", proxy.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if s, err := listen(proxy.addr, upstream); err == nil {
		s.Close()
		t.Fatal("port conflict ignored")
	}
	udp, err := net.ListenPacket("udp4", proxy.addr)
	if err != nil {
		t.Fatal(err)
	}
	udp.Close()
}

func TestUpstreamFailure_FR012(t *testing.T) {
	s, err := start("127.0.0.1:0", config.Config{}, []string{"127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	msg := new(dns.Msg).SetQuestion("other.example.", dns.TypeA)
	out, _, err := (&dns.Client{}).ExchangeContext(context.Background(), msg, s.addr)
	if err != nil || out.Rcode != dns.RcodeServerFailure {
		t.Fatal("expected SERVFAIL", err)
	}
}

func TestTunnelDNSSource_FR025(t *testing.T) {
	cfg := config.Config{Routes: []config.RouteConfig{{Dst: "2001:4860:4860::8888/128"}}}
	cfg.Features.Protect = []string{"2001:db8:53::/64"}
	s, err := start("127.0.0.1:0", cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r := *s.rules
	for _, source := range []string{"2001:db8::11", "2001:db8::12"} {
		s.SetSource(netip.MustParseAddr(source))
		for _, host := range []string{"[2001:4860:4860::8888]:53", "[2001:db8:53::1]:443"} {
			for _, network := range []string{"udp", "tcp"} {
				d := r.dialer(network, host)
				if d == nil || d.LocalAddr.Network() != network || d.LocalAddr.String() != "["+source+"]:0" {
					t.Fatal(host, network, d)
				}
			}
		}
		for _, host := range []string{"8.8.8.8:53", "[2001:4860:4860::8844]:53"} {
			if r.dialer("udp", host) != nil {
				t.Fatal("unexpected source override", host)
			}
		}
	}
}
