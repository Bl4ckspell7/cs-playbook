package httpx

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	proxies := []netip.Prefix{netip.MustParsePrefix("10.89.0.0/24"), netip.MustParsePrefix("fd00::/8")}
	for name, tc := range map[string]struct {
		remote  string
		xff     []string
		trusted []netip.Prefix
		want    string
	}{
		"no proxy":                       {remote: "203.0.113.7:5000", want: "203.0.113.7"},
		"no proxy ignores the header":    {remote: "203.0.113.7:5000", xff: []string{"198.51.100.1"}, want: "203.0.113.7"},
		"untrusted remote ignores it":    {remote: "203.0.113.7:5000", xff: []string{"198.51.100.1"}, trusted: proxies, want: "203.0.113.7"},
		"one trusted proxy":              {remote: "10.89.0.5:4000", xff: []string{"198.51.100.1"}, trusted: proxies, want: "198.51.100.1"},
		"spoofed entries stay left":      {remote: "10.89.0.5:4000", xff: []string{"1.2.3.4, 198.51.100.1"}, trusted: proxies, want: "198.51.100.1"},
		"two trusted proxies":            {remote: "10.89.0.5:4000", xff: []string{"198.51.100.1, 10.89.0.9"}, trusted: proxies, want: "198.51.100.1"},
		"several header lines":           {remote: "10.89.0.5:4000", xff: []string{"1.2.3.4", "198.51.100.1"}, trusted: proxies, want: "198.51.100.1"},
		"trusted proxy without a header": {remote: "10.89.0.5:4000", trusted: proxies, want: "10.89.0.5"},
		"garbage stops the walk":         {remote: "10.89.0.5:4000", xff: []string{"198.51.100.1, nonsense"}, trusted: proxies, want: "10.89.0.5"},
		"IPv6 through a proxy":           {remote: "[fd00::2]:4000", xff: []string{"2001:db8::1"}, trusted: proxies, want: "2001:db8::1"},
		"mapped IPv4 is plain IPv4":      {remote: "[::ffff:203.0.113.7]:5000", want: "203.0.113.7"},
		"no address":                     {remote: "@", want: "invalid IP"},
	} {
		t.Run(name, func(t *testing.T) {
			var got netip.Addr
			h := ClientIP(tc.trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = ClientIPFrom(r.Context())
			}))
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remote
			for _, v := range tc.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			h.ServeHTTP(httptest.NewRecorder(), r)
			if got.String() != tc.want {
				t.Errorf("client IP %s, want %s", got, tc.want)
			}
		})
	}
}
