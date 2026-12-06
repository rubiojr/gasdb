package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientIPMiddleware(t *testing.T) {
	for _, tt := range []struct {
		name, peer string
		xff        []string
		ip, key    string
	}{
		{
			name: "direct loopback request uses the socket",
			peer: "127.0.0.1:4000", ip: "127.0.0.1", key: "127.0.0.1",
		},
		{
			name: "non-loopback peer cannot supply forwarding headers",
			peer: "192.0.2.10:4000", xff: []string{"198.51.100.10"}, ip: "192.0.2.10", key: "192.0.2.10",
		},
		{
			name: "loopback proxy uses the nearest untrusted hop across headers",
			peer: "127.0.0.1:4000", xff: []string{"198.51.100.10", "192.0.2.10, 127.0.0.2"}, ip: "192.0.2.10", key: "192.0.2.10",
		},
		{
			name: "malformed hop falls back to the socket",
			peer: "127.0.0.1:4000", xff: []string{"198.51.100.10, invalid, 127.0.0.2"}, ip: "127.0.0.1", key: "127.0.0.1",
		},
		{
			name: "IPv6 loopback proxy and client prefix masking",
			peer: "[::1]:4000", xff: []string{"2001:db8:1:2::abcd"}, ip: "2001:db8:1:2::abcd", key: "2001:db8:1:2::",
		},
		{
			name: "IPv4-mapped peer and client",
			peer: "[::ffff:127.0.0.1]:4000", xff: []string{"::ffff:192.0.2.10"}, ip: "192.0.2.10", key: "192.0.2.10",
		},
		{
			name: "invalid socket peer cannot supply a client IP",
			peer: "invalid", xff: []string{"198.51.100.10"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
			r.RemoteAddr = tt.peer
			for _, value := range tt.xff {
				r.Header.Add("X-Forwarded-For", value)
			}
			r.Header.Set("X-Real-IP", "198.51.100.1")
			r.Header.Set("True-Client-IP", "198.51.100.2")
			handler := clientIPMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.peer, r.RemoteAddr)
				assert.Equal(t, tt.ip, middleware.GetClientIP(r.Context()))
				key, err := clientIPKey(r)
				require.NoError(t, err)
				assert.Equal(t, tt.key, key)
				w.WriteHeader(http.StatusNoContent)
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, r)
			assert.Equal(t, http.StatusNoContent, response.Code)
		})
	}
}
