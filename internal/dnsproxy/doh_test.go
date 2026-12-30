package dnsproxy

import (
	"context"
	"github.com/miekg/dns"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDoHCache_FR023(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/dns-message" {
			t.Error("bad request")
		}
		raw, _ := io.ReadAll(r.Body)
		req := new(dns.Msg)
		if err := req.Unpack(raw); err != nil {
			t.Error(err)
			return
		}
		reply := new(dns.Msg).SetReply(req)
		rr, _ := dns.NewRR("probe.example. 60 IN AAAA 2001:db8::42")
		reply.Answer = []dns.RR{rr}
		b, _ := reply.Pack()
		w.Header().Set("Content-Type", "application/dns-message")
		_, _ = w.Write(b)
	}))
	defer server.Close()
	r := rules{ctx: context.Background(), doh: server.URL, client: server.Client(), cache: &answerCache{entries: map[dns.Question]cached{}}}
	q := new(dns.Msg).SetQuestion("probe.example.", dns.TypeAAAA)
	for i := 0; i < 2; i++ {
		q.Id++
		m := r.resolve(q, "udp")
		if len(m.Answer) != 1 || m.Id != q.Id {
			t.Fatal(m)
		}
	}
	if hits.Load() != 1 {
		t.Fatal("cache miss")
	}
	key := q.Question[0]
	item := r.cache.entries[key]
	item.at = time.Now().Add(-time.Hour)
	r.cache.entries[key] = item
	r.resolve(q, "udp")
	if hits.Load() != 2 {
		t.Fatal("stale cached entry")
	}
}
