package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

func clientIPMiddleware(next http.Handler) http.Handler {
	// GasDB binds to loopback for a local Caddy/naked proxy. Only trust XFF
	// from a loopback socket peer; that proxy must sanitize XFF from clients.
	// Local processes that can connect directly are inside this trust boundary.
	// Chi's CIDRs filter hops in XFF; they don't validate the socket peer.
	forwarded := middleware.ClientIPFromXFF("127.0.0.0/8", "::1/128")(next)
	return middleware.ClientIPFromRemoteAddr(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if middleware.GetClientIPAddr(r.Context()).IsLoopback() {
			forwarded.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func clientRateLimit(limit int, window time.Duration, onLimit http.HandlerFunc) func(http.Handler) http.Handler {
	return httprate.LimitBy(limit, window, clientIPKey, httprate.WithLimitHandler(onLimit))
}

func clientIPKey(r *http.Request) (string, error) {
	ip := middleware.GetClientIPAddr(r.Context())
	if !ip.IsValid() {
		// Share a bucket rather than trusting any request header.
		return "", nil
	}
	return httprate.CanonicalizeIP(ip.WithZone("").String()), nil
}
