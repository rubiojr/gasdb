package gasdb

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/rubiojr/gasdb/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackfillHistoryResumesWithoutChangingLivePrices(t *testing.T) {
	today := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	storage := openHistoryTestStorage(t)
	ctx := t.Context()
	price := historyTestPrices("1,456")
	data, err := json.Marshal(price)
	require.NoError(t, err)
	require.NoError(t, storage.SavePrices(ctx, today, data))
	require.NoError(t, storage.SavePrices(ctx, today.AddDate(0, 0, -2), data))
	// A normalized day can outlive its raw snapshot. Backfill must still skip it.
	_, err = storage.db.ExecContext(ctx, "DELETE FROM fuel_prices WHERE date = ?", "2026-12-04")
	require.NoError(t, err)

	var attempted []string
	fetchErr := &api.HistoricalStatusError{StatusCode: http.StatusServiceUnavailable}
	backfillPrices := historyTestPrices("1,234")
	fetch := func(_ context.Context, date time.Time) (*api.GasStationList, error) {
		dateStr := date.Format(time.DateOnly)
		attempted = append(attempted, dateStr)
		if dateStr == "2026-12-03" && fetchErr != nil {
			return nil, fetchErr
		}
		return backfillPrices, nil
	}
	filled, err := storage.backfillHistory(ctx, today, 4, 0, fetch)
	require.ErrorIs(t, err, fetchErr)
	assert.Equal(t, 1, filled)
	assert.Equal(t, []string{"2026-12-05", "2026-12-03"}, attempted)

	fetchErr = nil
	attempted = nil
	filled, err = storage.backfillHistory(ctx, today, 4, 0, fetch)
	require.NoError(t, err)
	assert.Equal(t, 2, filled)
	assert.Equal(t, []string{"2026-12-03", "2026-12-02"}, attempted)

	attempted = nil
	filled, err = storage.backfillHistory(ctx, today, 4, 0, fetch)
	require.NoError(t, err)
	assert.Zero(t, filled)
	assert.Empty(t, attempted)

	for date, want := range map[string]string{
		"2026-12-02": "1,234", "2026-12-03": "1,234", "2026-12-04": "1,456",
		"2026-12-05": "1,234", "2026-12-06": "1,456",
	} {
		var count int
		var price, bioethanol string
		err := storage.db.QueryRowContext(ctx, `
			SELECT COUNT(*), MIN(precio_gasolina_95_e5), MIN(porcentaje_bioetanol)
			FROM historic_prices WHERE date = ?`, date).Scan(&count, &price, &bioethanol)
		require.NoError(t, err)
		assert.Equal(t, 2, count, date)
		assert.Equal(t, want, price, date)
		assert.Equal(t, "5,0", bioethanol, date)
	}
	storedDates, err := storage.GetAllDates(ctx)
	require.NoError(t, err)
	assert.Equal(t, []time.Time{today}, storedDates)
	live, err := storage.GetLastPrices(ctx)
	require.NoError(t, err)
	assert.Equal(t, price, live)
}

func TestBackfillHistorySkipsUnavailableAndInvalidDays(t *testing.T) {
	today := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	storage := openHistoryTestStorage(t)
	prices := historyTestPrices("1,234")
	fetch := func(_ context.Context, date time.Time) (*api.GasStationList, error) {
		switch date.Day() {
		case 5:
			return nil, &api.HistoricalStatusError{StatusCode: http.StatusNotFound}
		case 4:
			return &api.GasStationList{ResultadoConsulta: api.ApiResultOK}, nil
		case 3:
			return &api.GasStationList{ResultadoConsulta: api.ApiResultOK, ListaEESSPrecio: []api.GasStation{{IDEESS: " "}}}, nil
		default:
			return prices, nil
		}
	}
	filled, err := storage.backfillHistory(t.Context(), today, 4, 0, fetch)
	require.NoError(t, err)
	assert.Equal(t, 1, filled)
	for day := 2; day <= 5; day++ {
		date := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
		hasDate, err := storage.hasHistoricDate(t.Context(), date.Format(time.DateOnly))
		require.NoError(t, err)
		assert.Equal(t, day == 2, hasDate, date)
	}
}

func TestBackfillHistoryStopsOnRateLimit(t *testing.T) {
	storage := openHistoryTestStorage(t)
	status := &api.HistoricalStatusError{StatusCode: http.StatusTooManyRequests}
	var attempted int
	fetch := func(_ context.Context, _ time.Time) (*api.GasStationList, error) {
		attempted++
		return nil, status
	}
	filled, err := storage.backfillHistory(t.Context(), time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), 90, 0, fetch)
	require.ErrorIs(t, err, status)
	assert.Zero(t, filled)
	assert.Equal(t, 1, attempted)
}

func openHistoryTestStorage(t *testing.T) *Storage {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	storage, err := NewStorage(t.Context(), filepath.Join(t.TempDir(), "prices.db"), logger)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, storage.Close()) })
	return storage
}

func historyTestPrices(price string) *api.GasStationList {
	return &api.GasStationList{
		ResultadoConsulta: api.ApiResultOK,
		ListaEESSPrecio: []api.GasStation{
			{IDEESS: "1000", PrecioGasolina95E5: price, PorcentajeBioEtanol: "5,0"},
			{IDEESS: "2000", PrecioGasolina95E5: price, PorcentajeBioEtanol: "5,0"},
		},
	}
}
