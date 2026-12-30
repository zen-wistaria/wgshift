package dnsproxy

import (
	"github.com/miekg/dns"
	"sync"
	"time"
)

// FR-023. Wildcards apply only below the named suffix, never its apex.
func (r rules) blocks(name string) bool {
	if r.blocked[name] {
		return true
	}
	for i := range len(name) {
		if name[i] == '.' && r.blocked["*"+name[i:]] {
			return true
		}
	}
	return false
}

type cached struct {
	msg *dns.Msg
	at  time.Time
	ttl uint32
}
type answerCache struct {
	sync.Mutex
	entries map[dns.Question]cached
}

func (c *answerCache) get(req *dns.Msg) *dns.Msg {
	c.Lock()
	defer c.Unlock()
	q := req.Question[0]
	item, ok := c.entries[q]
	if !ok {
		return nil
	}
	age := uint32(time.Since(item.at) / time.Second)
	if age >= item.ttl {
		delete(c.entries, q)
		return nil
	}
	resp := item.msg.Copy()
	resp.Id = req.Id
	for _, rr := range resp.Answer {
		rr.Header().Ttl -= age
	}
	return resp
}
func (c *answerCache) put(resp *dns.Msg) {
	if resp.Rcode != dns.RcodeSuccess || resp.Truncated || len(resp.Answer) == 0 || len(resp.Ns)+len(resp.Extra) > 0 {
		return
	}
	ttl := uint32(300)
	for _, rr := range resp.Answer {
		ttl = min(ttl, rr.Header().Ttl)
	}
	if ttl == 0 {
		return
	}
	c.Lock()
	defer c.Unlock()
	if len(c.entries) >= 512 {
		clear(c.entries)
	}
	c.entries[resp.Question[0]] = cached{resp.Copy(), time.Now(), ttl}
}
func (r rules) resolve(req *dns.Msg, network string) *dns.Msg {
	q := req.Question[0]
	use := r.cache != nil && (q.Qtype == dns.TypeA || q.Qtype == dns.TypeAAAA) && req.RecursionDesired && !req.CheckingDisabled && !req.AuthenticatedData && len(req.Extra) == 0
	if use {
		if hit := r.cache.get(req); hit != nil {
			return hit
		}
	}
	resp := r.forward(req, network)
	if use {
		r.cache.put(resp)
	}
	return resp
}
