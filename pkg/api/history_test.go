package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoricalRequest(t *testing.T) {
	date := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "snapshot", status: http.StatusOK, body: `{"ResultadoConsulta":"OK","ListaEESSPrecio":[{"IDEESS":"1000"}]}`},
		{name: "unavailable", status: http.StatusServiceUnavailable},
		{name: "rate limit", status: http.StatusTooManyRequests},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/EstacionesTerrestresHist/05-12-2026", r.URL.Path)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			client := &FuelPriceAPI{baseURL: server.URL + "/EstacionesTerrestresHist", httpClient: server.Client()}
			prices, err := client.FetchPricesForDateContext(t.Context(), date)
			if tc.status != http.StatusOK {
				var status *HistoricalStatusError
				require.ErrorAs(t, err, &status)
				assert.Equal(t, tc.status, status.StatusCode)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, ApiResultOK, prices.ResultadoConsulta)
			require.Len(t, prices.ListaEESSPrecio, 1)
			assert.Equal(t, "1000", prices.ListaEESSPrecio[0].IDEESS)
		})
	}
}

func TestHistoricalRequestRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Stream beyond the limit without declaring a Content-Length.
		chunk := make([]byte, 64<<10)
		for sent := 0; sent <= maxHistoricBodySize; sent += len(chunk) {
			if _, err := w.Write(chunk); err != nil {
				return // the client may close as soon as it reaches the limit
			}
		}
	}))
	defer server.Close()
	client := &FuelPriceAPI{baseURL: server.URL, httpClient: server.Client()}
	_, err := client.FetchPricesForDateContext(t.Context(), time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
	require.ErrorContains(t, err, "historical price response exceeds")
}

func TestHistoricalRequestCancellation(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	client := &FuelPriceAPI{baseURL: server.URL, httpClient: server.Client()}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := client.FetchPricesForDateContext(ctx, time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
		errCh <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("request did not reach server")
	}
	cancel()
	select {
	case err := <-errCh:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("request did not return after cancellation")
	}
}
