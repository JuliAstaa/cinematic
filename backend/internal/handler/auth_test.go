package handler

import (
	"net/http/httptest"
	"testing"
)

func TestClient(t *testing.T) {
	for _, c := range []struct {
		name, cloudflare, forwarded string
		trust                       bool
		want                        string
	}{
		{"tunnel", "203.0.113.7", "172.18.0.1", true, "203.0.113.7"},
		{"tunnel, IPv6", "2001:db8:1:2:aaaa::1", "172.18.0.1", true, "2001:db8:1:2::/64"},
		{"direct", "", "6.6.6.6, 192.168.1.40", true, "192.168.1.40"},
		{"nonsense", "x\ny", "192.168.1.40", true, "192.168.1.40"},
		{"no proxy", "203.0.113.7", "6.6.6.6", false, "192.0.2.1"},
	} {
		r := httptest.NewRequest("POST", "/", nil) // from 192.0.2.1
		r.Header.Set("CF-Connecting-IP", c.cloudflare)
		r.Header.Set("X-Forwarded-For", c.forwarded)
		if got := (&Handler{trustProxy: c.trust}).client(r); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
