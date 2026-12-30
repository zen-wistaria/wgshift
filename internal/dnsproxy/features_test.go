package dnsproxy

import "testing"

func TestWildcard_FR023(t *testing.T) {
	r := rules{blocked: map[string]bool{"*.example.com": true}}
	for _, name := range []string{"a.example.com", "b.a.example.com"} {
		if !r.blocks(name) {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"example.com", "a.notexample.com"} {
		if r.blocks(name) {
			t.Fatal(name)
		}
	}
}
