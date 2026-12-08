package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/rubiojr/gasdb/_server/internal/version"
	"github.com/rubiojr/gasdb/internal/gasdb"
)

const (
	healthPath         = "/healthz"
	upstreamHealthPath = "/healthz/upstream"
	healthCheckTimeout = 2 * time.Second

	// Allow yesterday's snapshot so the day boundary never reads as stale.
	maxSnapshotAgeDays = 1
	// Tolerate one failed fetch; the first retry follows 15 minutes later.
	upstreamFailureThreshold = 2

	healthOK      = "ok"
	healthError   = "error"
	healthNoData  = "no_data"
	healthStale   = "stale"
	healthFailing = "failing"
)

// updateState is the outcome of the most recent price updates.
type updateState struct {
	LastAttempt         time.Time `json:"last_attempt,omitzero"`
	LastSuccess         time.Time `json:"last_success,omitzero"`
	LastError           string    `json:"last_error,omitempty"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
}

// updateTracker records price update attempts for the upstream health check.
// It starts empty on every restart; the stored snapshot date covers that gap.
type updateTracker struct {
	mu    sync.Mutex
	state updateState
}

func (t *updateTracker) record(at time.Time, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.state.LastAttempt = at
	if err != nil {
		t.state.LastError = err.Error()
		t.state.ConsecutiveFailures++
		return
	}
	t.state.LastSuccess = at
	t.state.LastError = ""
	t.state.ConsecutiveFailures = 0
}

func (t *updateTracker) snapshot() updateState {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

type serviceHealth struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

type upstreamHealth struct {
	Status      string `json:"status"`
	StorageDate string `json:"storage_date,omitempty"`
	updateState
}

type healthHandler struct {
	storage *gasdb.Storage
	updates *updateTracker
	logger  *slog.Logger
	now     func() time.Time
}

// service reports whether the server can answer requests from its database,
// independently of how fresh the stored prices are.
func (h healthHandler) service(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
	defer cancel()
	response := serviceHealth{Status: healthOK, Version: version.String()}
	if _, err := h.storage.GetLastUpdateDate(ctx); err != nil {
		h.logger.Error("Service health check failed", "error", err)
		response.Status = healthError
	}
	h.write(w, response.Status, response)
}

// upstream reports whether prices from the Ministry API are present, recent,
// and still being refreshed.
func (h healthHandler) upstream(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
	defer cancel()
	response := upstreamHealth{Status: healthOK, updateState: h.updates.snapshot()}
	date, err := h.storage.GetLastUpdateDate(ctx)
	if err != nil {
		h.logger.Error("Upstream health check failed", "error", err)
		response.Status = healthError
		h.write(w, response.Status, response)
		return
	}
	if date != nil {
		response.StorageDate = date.Format(time.DateOnly)
	}
	response.Status = upstreamStatus(response.StorageDate, response.ConsecutiveFailures, h.now())
	h.write(w, response.Status, response)
}

func upstreamStatus(storageDate string, failures int, now time.Time) string {
	// Snapshot dates use the server's local calendar day, as SavePrices does.
	cutoff := now.AddDate(0, 0, -maxSnapshotAgeDays).Format(time.DateOnly)
	switch {
	case storageDate == "":
		return healthNoData
	case storageDate < cutoff:
		return healthStale
	case failures >= upstreamFailureThreshold:
		return healthFailing
	default:
		return healthOK
	}
}

func (h healthHandler) write(w http.ResponseWriter, status string, value any) {
	code := http.StatusOK
	if status != healthOK {
		code = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.Error("Writing health response failed", "error", err)
	}
}

// skipHealth applies middleware to every request except health checks, which
// monitors poll frequently and which must not consume the client rate limit.
func skipHealth(middleware func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		wrapped := middleware(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == healthPath || r.URL.Path == upstreamHealthPath {
				next.ServeHTTP(w, r)
				return
			}
			wrapped.ServeHTTP(w, r)
		})
	}
}
