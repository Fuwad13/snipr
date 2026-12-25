package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func TestClientIP(t *testing.T) {
	h := ClientIP("s3cret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(middleware.GetClientIP(r.Context())))
	}))
	cases := []struct {
		name, remote, secret, clientIP, xff, want string
	}{
		{"valid secret", "203.0.113.9:1234", "s3cret", "198.51.100.7", "", "198.51.100.7"},
		{"wrong secret ignores header", "203.0.113.9:1234", "nope", "198.51.100.7", "", "203.0.113.9"},
		{"no secret ignores header", "203.0.113.9:1234", "", "198.51.100.7", "", "203.0.113.9"},
		{"loopback xff fallback", "127.0.0.1:1234", "", "", "198.51.100.7", "198.51.100.7"},
		{"untrusted xff ignored", "203.0.113.9:1234", "", "", "198.51.100.7", "203.0.113.9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = c.remote
			if c.secret != "" {
				r.Header.Set(ProxySecretHeader, c.secret)
			}
			if c.clientIP != "" {
				r.Header.Set(ClientIPHeader, c.clientIP)
			}
			if c.xff != "" {
				r.Header.Set("X-Forwarded-For", c.xff)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if got := w.Body.String(); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestClientLocation(t *testing.T) {
	var got Location
	h := ClientIP("s3cret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = LocationFromContext(r.Context())
	}))
	cases := []struct {
		name, secret, city string
		want               Location
	}{
		{"valid secret", "s3cret", "Dhaka", Location{"BD", "C", "Dhaka"}},
		{"encoded city", "s3cret", "S%C3%A3o%20Paulo", Location{"BD", "C", "São Paulo"}},
		{"malformed encoding", "s3cret", "100%", Location{"BD", "C", "100%"}},
		{"wrong secret", "nope", "Dhaka", Location{}},
		{"no secret", "", "Dhaka", Location{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got = Location{}
			r := httptest.NewRequest("GET", "/", nil)
			if c.secret != "" {
				r.Header.Set(ProxySecretHeader, c.secret)
			}
			r.Header.Set(ClientIPHeader, "198.51.100.7")
			r.Header.Set(ClientCountryHeader, "BD")
			r.Header.Set(ClientRegionHeader, "C")
			r.Header.Set(ClientCityHeader, c.city)
			h.ServeHTTP(httptest.NewRecorder(), r)
			if got != c.want {
				t.Fatalf("got %+v want %+v", got, c.want)
			}
		})
	}
}
