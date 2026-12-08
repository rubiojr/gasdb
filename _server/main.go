package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v2"
	"github.com/patrickmn/go-cache"
	"github.com/rubiojr/gasdb/_server/internal/version"
	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/rubiojr/gasdb/internal/gasdb"
)

const (
	defaultPort                   = 8080
	geocodingCacheTTL             = 30 * time.Minute
	geocodingCacheCleanupInterval = 90 * time.Minute
	geocodingTimeout              = 10 * time.Second
	logQuietDownPeriod            = 10 * time.Second
	requestsPerMinute             = 20

	serverReadHeaderTimeout = 5 * time.Second
	serverReadTimeout       = 15 * time.Second
	// Location lookup can make two outbound geocoding requests.
	serverWriteTimeout = 30 * time.Second
	serverIdleTimeout  = 60 * time.Second
)

func main() {
	port := flag.Int("port", defaultPort, "HTTP server port")
	dbPath := flag.String("db", "fuel_prices.db", "Path to the database file")
	showVersion := flag.Bool("version", false, "Print server version and exit")
	mapStyle := flag.String("map-style", DefaultMapStyle, "MapLibre style URL for the results map")
	flag.Parse()
	if *showVersion {
		fmt.Println("gasdb-server " + version.String())
		return
	}
	if err := validateMapStyle(*mapStyle); err != nil {
		log.Fatal(err)
	}

	if err := runServer(*port, *dbPath, *mapStyle); err != nil {
		log.Fatal(err)
	}
}

func runServer(port int, dbPath, mapStyle string) error {
	logger := httplog.NewLogger("gasdb", httplog.Options{
		JSON:            false,
		LogLevel:        slog.LevelDebug,
		Concise:         true,
		QuietDownPeriod: logQuietDownPeriod,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	storage, err := gasdb.NewStorage(ctx, dbPath, logger.Logger)
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}
	defer func() {
		if err := storage.Close(); err != nil {
			logger.Error("Error closing storage", "error", err)
		}
	}()

	geocoder := &locationGeocoder{
		client:   &http.Client{Timeout: geocodingTimeout},
		endpoint: "https://nominatim.openstreetmap.org/search",
		cache:    cache.New(geocodingCacheTTL, geocodingCacheCleanupInterval),
		interval: time.Second,
	}

	updates := &updateTracker{}
	server := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		Handler:           newRouter(storage, geocoder, logger, mapStyle, updates),
		ReadHeaderTimeout: serverReadHeaderTimeout,
		ReadTimeout:       serverReadTimeout,
		WriteTimeout:      serverWriteTimeout,
		IdleTimeout:       serverIdleTimeout,
	}

	// Bind before starting price updates so a port conflict does no background work.
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return err
	}

	// Stop price updates before closing storage if serving fails.
	updatesDone := make(chan struct{})
	go func() {
		defer close(updatesDone)
		runPriceUpdates(ctx, storage, updates, logger.Logger)
	}()
	defer func() {
		cancel()
		<-updatesDone
	}()

	logger.Debug("Starting server on", "addr", server.Addr)
	return server.Serve(listener)
}

func newRouter(storage *gasdb.Storage, geocoder *locationGeocoder, logger *httplog.Logger, mapStyle string,
	updates *updateTracker,
) *chi.Mux {
	r := chi.NewRouter()
	r.Use(clientIPMiddleware)
	r.Use(skipHealth(httplog.RequestLogger(logger)))
	r.Use(middleware.Recoverer)
	jsonAPI := apiHandler{storage: storage, geocoder: geocoder, logger: logger.Logger}
	r.Use(skipHealth(clientRateLimit(requestsPerMinute, time.Minute, jsonAPI.rateLimited)))
	health := healthHandler{storage: storage, updates: updates, logger: logger.Logger, now: time.Now}
	r.Get(healthPath, health.service)
	r.Get(upstreamHealthPath, health.upstream)
	r.Get("/api/search", jsonAPI.search)
	r.Get("/api/stats", jsonAPI.stats)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		t := translations.GetTranslations(translations.GetLanguageFromQuery(r.URL.Query().Get("lang")))
		renderHome(w, r, storage, logger.Logger, t)
	})
	r.Get("/station/{id}", func(w http.ResponseWriter, r *http.Request) {
		t := translations.GetTranslations(translations.GetLanguageFromQuery(r.URL.Query().Get("lang")))
		renderStation(w, r, storage, logger.Logger, chi.URLParam(r, "id"), mapStyle, t)
	})
	web := webSearchHandler{storage: storage, geocoder: geocoder, logger: logger.Logger, mapStyle: mapStyle}
	r.Get("/search", web.search)
	return r
}

const (
	priceUpdateInterval  = 6 * time.Hour
	priceRetryMin        = 15 * time.Minute
	priceRetryMax        = 2 * time.Hour
	priceRetryMultiplier = 2

	// Raw daily snapshots are large JSON blobs; only recent ones are needed.
	pricesRetentionDays = 2
	// Per-station price history kept in historic_prices (~3 months).
	historyRetentionDays = 90
	historyFetchInterval = 2 * time.Second
	historyPassTimeout   = 5 * time.Minute
)

// runPriceUpdates refreshes prices periodically. Old records are only pruned
// after a successful update, so an upstream outage never empties the database.
func runPriceUpdates(ctx context.Context, storage *gasdb.Storage, updates *updateTracker, logger *slog.Logger) {
	retry := priceRetryMin
	for ctx.Err() == nil {
		next := time.Now().Add(priceUpdateInterval)
		err := updatePrices(ctx, storage, logger)
		updates.record(time.Now(), err)
		if err == nil {
			retry = priceRetryMin
			backfillPriceHistory(ctx, storage, logger)
		} else {
			next = time.Now().Add(retry)
			logger.Warn("Price update failed, retrying", "in", retry.String())
			retry = min(retry*priceRetryMultiplier, priceRetryMax)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}

func backfillPriceHistory(ctx context.Context, storage *gasdb.Storage, logger *slog.Logger) {
	passCtx, cancel := context.WithTimeout(ctx, historyPassTimeout)
	defer cancel()

	filled, err := storage.BackfillHistory(passCtx, time.Now(), historyRetentionDays, historyFetchInterval)
	if err != nil {
		logger.Warn("Price history backfill paused", "days_filled", filled, "error", err)
		return
	}
	if filled > 0 {
		logger.Info("Price history backfill finished", "days_filled", filled)
	}
}

func updatePrices(ctx context.Context, storage *gasdb.Storage, logger *slog.Logger) error {
	log.Println("Updating prices")
	if err := storage.UpdateDB(ctx); err != nil {
		logger.Error("Error updating prices, skipping cleanup", "error", err)
		return err
	}
	logger.Info("Price update completed successfully")

	log.Println("Prices deleting old records")
	if err := storage.DeleteOldRecords(ctx, pricesRetentionDays, historyRetentionDays); err != nil {
		logger.Error("Error deleting old records", "error", err)
	} else {
		logger.Info("Old records cleanup completed successfully")
	}
	log.Println("Prices vacuuming database")
	if err := storage.VacuumDatabase(ctx); err != nil {
		logger.Error("Error vacuuming database", "error", err)
	} else {
		logger.Info("Database vacuum completed successfully")
	}
	return nil
}
