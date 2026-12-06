package gasdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/rubiojr/gasdb/pkg/api"
)

// BackfillHistory fills gaps in the days before today, newest first. It writes
// only to historic_prices and leaves completed days in place on interruption.
func (s *Storage) BackfillHistory(ctx context.Context, today time.Time, days int, interval time.Duration) (int, error) {
	client := api.NewFuelPriceAPI()
	return s.backfillHistory(ctx, today, days, interval, client.FetchPricesForDateContext)
}

func (s *Storage) backfillHistory(ctx context.Context, today time.Time, days int, interval time.Duration,
	fetch func(context.Context, time.Time) (*api.GasStationList, error),
) (int, error) {
	var filled int
	var attempted bool
	for offset := 1; offset <= days; offset++ {
		date := today.AddDate(0, 0, -offset)
		dateStr := date.Format(time.DateOnly)
		ok, err := s.hasHistoricDate(ctx, dateStr)
		if err != nil {
			return filled, fmt.Errorf("checking history for %s: %w", dateStr, err)
		}
		if ok {
			continue
		}

		if attempted {
			select {
			case <-ctx.Done():
				return filled, ctx.Err()
			case <-time.After(interval):
			}
		}
		attempted = true

		saved, err := s.fillHistoricDate(ctx, date, fetch)
		if err != nil {
			return filled, fmt.Errorf("backfilling history for %s: %w", dateStr, err)
		}
		if saved {
			filled++
		}
	}
	return filled, nil
}

func (s *Storage) hasHistoricDate(ctx context.Context, date string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM historic_prices WHERE date = ?)", date).Scan(&exists)
	return exists, err
}

func (s *Storage) fillHistoricDate(ctx context.Context, date time.Time,
	fetch func(context.Context, time.Time) (*api.GasStationList, error),
) (bool, error) {
	dateStr := date.Format(time.DateOnly)
	prices, err := fetch(ctx, date)
	if err != nil {
		var status *api.HistoricalStatusError
		if errors.As(err, &status) && (status.StatusCode == http.StatusNotFound || status.StatusCode == http.StatusGone) {
			s.log.Debug("No historical prices for date", "date", dateStr, "status", status.StatusCode)
			return false, nil
		}
		// Stop the pass on an outage or rate limit instead of requesting older dates.
		return false, err
	}
	if !validHistoricPrices(prices) {
		s.log.Warn("Skipping invalid historical prices", "date", dateStr)
		return false, nil
	}

	return s.saveHistoricDate(ctx, dateStr, prices)
}

func validHistoricPrices(prices *api.GasStationList) bool {
	if prices.ResultadoConsulta != api.ApiResultOK || len(prices.ListaEESSPrecio) == 0 {
		return false
	}
	for i := range prices.ListaEESSPrecio {
		if strings.TrimSpace(prices.ListaEESSPrecio[i].IDEESS) == "" {
			return false
		}
	}
	return true
}

func (s *Storage) saveHistoricDate(ctx context.Context, date string, prices *api.GasStationList) (bool, error) {
	data, err := json.Marshal(prices)
	if err != nil {
		return false, fmt.Errorf("encoding historical snapshot: %w", err)
	}
	// Recheck in the insert so a concurrent import cannot be overwritten.
	//nolint:gosec // G202: Only fixed SQL fragments are combined; snapshot data is bound below.
	query := fmt.Sprintf(historicPricesInsert, "?1", "?2") + `
		WHERE NOT EXISTS (SELECT 1 FROM historic_prices WHERE date = ?1)`
	res, err := s.db.ExecContext(ctx, query, date, data)
	if err != nil {
		return false, fmt.Errorf("writing historical snapshot: %w", err)
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}
