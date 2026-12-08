package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-chi/httplog/v2"
	"github.com/rubiojr/gasdb/_server/internal/version"
	"github.com/rubiojr/gasdb/internal/gasdb"
	"github.com/rubiojr/gasdb/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var healthNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.Local)

func healthFixture(t *testing.T) healthHandler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	storage, err := gasdb.NewStorage(context.Background(), filepath.Join(t.TempDir(), "prices.db"), logger)
	require.NoError(t, err)
	// Close is idempotent, so tests may close the database early.
	t.Cleanup(func() { require.NoError(t, storage.Close()) })
	return healthHandler{
		storage: storage,
		updates: &updateTracker{},
		logger:  logger,
		now:     func() time.Time { return healthNow },
	}
}

func saveHealthSnapshot(t *testing.T, storage *gasdb.Storage, date time.Time) {
	t.Helper()
	data, err := json.Marshal(&api.GasStationList{
		ResultadoConsulta: api.ApiResultOK,
		ListaEESSPrecio:   []api.GasStation{{IDEESS: "1", Latitud: "0", Longitud: "0"}},
	})
	require.NoError(t, err)
	require.NoError(t, storage.SavePrices(context.Background(), date, data))
}

func healthCall(t *testing.T, handler http.HandlerFunc, response any) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	handler(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, healthPath, http.NoBody))
	assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), response), "%s", w.Body.String())
	return w
}

func TestUpdateTracker(t *testing.T) {
	tracker := &updateTracker{}
	first := healthNow
	second := first.Add(15 * time.Minute)
	third := second.Add(30 * time.Minute)

	tracker.record(first, errors.New("unexpected status code: 503"))
	tracker.record(second, errors.New("unexpected status code: 503"))
	state := tracker.snapshot()
	assert.Equal(t, second, state.LastAttempt)
	assert.True(t, state.LastSuccess.IsZero())
	assert.Equal(t, "unexpected status code: 503", state.LastError)
	assert.Equal(t, 2, state.ConsecutiveFailures)

	tracker.record(third, nil)
	assert.Equal(t, updateState{LastAttempt: third, LastSuccess: third}, tracker.snapshot())
}

func TestServiceHealth(t *testing.T) {
	t.Run("ok without prices", func(t *testing.T) {
		h := healthFixture(t)
		var body serviceHealth
		w := healthCall(t, h.service, &body)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, serviceHealth{Status: healthOK, Version: version.String()}, body)
	})

	t.Run("database unavailable", func(t *testing.T) {
		h := healthFixture(t)
		require.NoError(t, h.storage.Close())
		var body serviceHealth
		w := healthCall(t, h.service, &body)
		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.Equal(t, healthError, body.Status)
		assert.NotContains(t, w.Body.String(), "closed", "database errors stay in the logs")
	})
}

func TestUpstreamHealth(t *testing.T) {
	tests := []struct {
		name        string
		snapshotAge int // days before healthNow; negative means no snapshot
		failures    int
		wantCode    int
		wantStatus  string
		wantDate    string
	}{
		{"no snapshot", -1, 0, http.StatusServiceUnavailable, healthNoData, ""},
		{"no snapshot while failing", -1, 3, http.StatusServiceUnavailable, healthNoData, ""},
		{"today", 0, 0, http.StatusOK, healthOK, "2026-12-08"},
		{"yesterday", 1, 0, http.StatusOK, healthOK, "2026-12-07"},
		{"one failure is tolerated", 0, 1, http.StatusOK, healthOK, "2026-12-08"},
		{"repeated failures", 0, upstreamFailureThreshold, http.StatusServiceUnavailable, healthFailing, "2026-12-08"},
		{"two days old", 2, 0, http.StatusServiceUnavailable, healthStale, "2026-12-06"},
		{"stale while failing", 2, 3, http.StatusServiceUnavailable, healthStale, "2026-12-06"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := healthFixture(t)
			if tt.snapshotAge >= 0 {
				saveHealthSnapshot(t, h.storage, healthNow.AddDate(0, 0, -tt.snapshotAge))
			}
			for range tt.failures {
				h.updates.record(healthNow, errors.New("unexpected status code: 503"))
			}

			var body upstreamHealth
			w := healthCall(t, h.upstream, &body)
			assert.Equal(t, tt.wantCode, w.Code)
			assert.Equal(t, tt.wantStatus, body.Status)
			assert.Equal(t, tt.wantDate, body.StorageDate)
			assert.Equal(t, tt.failures, body.ConsecutiveFailures)
			if tt.failures > 0 {
				assert.Equal(t, "unexpected status code: 503", body.LastError)
			}
		})
	}

	t.Run("recovers after a successful update", func(t *testing.T) {
		h := healthFixture(t)
		saveHealthSnapshot(t, h.storage, healthNow)
		h.updates.record(healthNow, errors.New("unexpected status code: 503"))
		h.updates.record(healthNow, errors.New("unexpected status code: 503"))
		h.updates.record(healthNow.Add(time.Hour), nil)

		var body upstreamHealth
		w := healthCall(t, h.upstream, &body)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, healthOK, body.Status)
		assert.Empty(t, body.LastError)
		assert.Equal(t, healthNow.Add(time.Hour), body.LastSuccess.Local())
	})

	t.Run("database unavailable", func(t *testing.T) {
		h := healthFixture(t)
		require.NoError(t, h.storage.Close())
		var body upstreamHealth
		w := healthCall(t, h.upstream, &body)
		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.Equal(t, healthError, body.Status)
	})
}

func TestHealthRoutesSkipRateLimit(t *testing.T) {
	h := healthFixture(t)
	logger := httplog.NewLogger("gasdb-test", httplog.Options{Writer: io.Discard})
	router := newRouter(h.storage, nil, logger, DefaultMapStyle, h.updates)

	get := func(path string) int {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
		return w.Code
	}
	for range requestsPerMinute + 5 {
		require.Equal(t, http.StatusOK, get(healthPath))
		require.Equal(t, http.StatusServiceUnavailable, get(upstreamHealthPath))
	}
	// Other routes still share the per-client budget.
	for range requestsPerMinute {
		require.Equal(t, http.StatusServiceUnavailable, get("/api/stats"))
	}
	assert.Equal(t, http.StatusTooManyRequests, get("/api/stats"))
}
