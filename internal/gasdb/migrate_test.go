package gasdb

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// legacySchema is the schema from the first release, before the id_* columns
// in historic_prices lost their underscores.
//
//go:embed testdata/legacy_schema.sql
var legacySchema string

func TestNewStorageRenamesLegacyHistoricColumns(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	createLegacyDB(t, dbPath, legacySnapshot(t, "9"))

	storage := openTestStorageAt(t, dbPath)
	columns, err := historicPricesColumns(ctx, storage.db)
	require.NoError(t, err)
	for _, c := range legacyHistoricColumns {
		assert.False(t, columns[c.from], c.from)
		assert.True(t, columns[c.to], c.to)
	}

	// The legacy trigger keeps working after the rename, and backfill can write
	// the renamed columns.
	require.NoError(t, storage.SavePrices(ctx, time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), legacySnapshot(t, "7")))
	saved, err := storage.saveHistoricDate(ctx, "2026-12-02", historyTestPrices("1,234"))
	require.NoError(t, err)
	assert.True(t, saved)

	for date, want := range map[string]string{"2026-12-01": "9", "2026-12-02": "", "2026-12-03": "7"} {
		var idMunicipio sql.NullString
		err := storage.db.QueryRowContext(ctx,
			"SELECT idmunicipio FROM historic_prices WHERE date = ? AND ideess = '1000'", date).Scan(&idMunicipio)
		require.NoError(t, err, date)
		assert.Equal(t, want, idMunicipio.String, date)
	}

	// Opening the migrated database again is a no-op.
	require.NoError(t, storage.Close())
	reopened := openTestStorageAt(t, dbPath)
	var count int
	require.NoError(t, reopened.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM historic_prices").Scan(&count))
	assert.Equal(t, 6, count)
}

func TestNewStorageRejectsAmbiguousHistoricColumns(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	createLegacyDB(t, dbPath, legacySnapshot(t, "9"))
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "ALTER TABLE historic_prices ADD COLUMN idprovincia TEXT")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	storage, err := NewStorage(t.Context(), dbPath, logger)
	require.ErrorContains(t, err, "both id_provincia and idprovincia")
	assert.Nil(t, storage)

	// Nothing is renamed when the schema is ambiguous.
	db, err = sql.Open("sqlite3", "file:"+dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	columns, err := historicPricesColumns(t.Context(), db)
	require.NoError(t, err)
	assert.True(t, columns["id_municipio"])
	assert.False(t, columns["idmunicipio"])
}

// createLegacyDB builds a database with the first-release schema and stores
// one snapshot through its trigger.
func createLegacyDB(t *testing.T, dbPath string, snapshot []byte) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()

	_, err = db.ExecContext(t.Context(), legacySchema)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(),
		"INSERT INTO fuel_prices (date, data) VALUES ('2026-12-01', ?)", string(snapshot))
	require.NoError(t, err)

	var idMunicipio string
	require.NoError(t, db.QueryRowContext(t.Context(),
		"SELECT id_municipio FROM historic_prices WHERE ideess = '1000'").Scan(&idMunicipio))
	require.Equal(t, "9", idMunicipio)
}

func legacySnapshot(t *testing.T, idMunicipio string) []byte {
	t.Helper()
	prices := historyTestPrices("1,456")
	for i := range prices.ListaEESSPrecio {
		prices.ListaEESSPrecio[i].IDMunicipio = idMunicipio
	}
	data, err := json.Marshal(prices)
	require.NoError(t, err)
	return data
}

func openTestStorageAt(t *testing.T, dbPath string) *Storage {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	storage, err := NewStorage(t.Context(), dbPath, logger)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, storage.Close()) })
	return storage
}
