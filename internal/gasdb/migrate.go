package gasdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type columnRename struct{ from, to string }

// legacyHistoricColumns maps historic_prices column names from the original
// schema to the names the code writes. CREATE TABLE IF NOT EXISTS leaves an
// existing table untouched, so databases created before the rename keep them.
var legacyHistoricColumns = []columnRename{
	{"id_municipio", "idmunicipio"},
	{"id_provincia", "idprovincia"},
	{"id_ccaa", "idccaa"},
}

// renameLegacyHistoricColumns renames legacy historic_prices columns in one
// transaction. SQLite rewrites the stored insert_historic_prices trigger to the
// new names, so live imports and backfill end up writing the same columns.
func (s *Storage) renameLegacyHistoricColumns(ctx context.Context) error {
	columns, err := historicPricesColumns(ctx, s.db)
	if err != nil {
		return err
	}

	renames, err := pendingRenames(columns, legacyHistoricColumns)
	if err != nil || len(renames) == 0 {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting column rename transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			s.log.Warn("Rolling back historic_prices column rename", "error", err)
		}
	}()

	for _, c := range renames {
		//nolint:gosec // G202: Column names come from the fixed legacyHistoricColumns list.
		query := "ALTER TABLE historic_prices RENAME COLUMN " + c.from + " TO " + c.to
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("renaming historic_prices column %s to %s: %w", c.from, c.to, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing historic_prices column rename: %w", err)
	}

	for _, c := range renames {
		s.log.Info("Renamed legacy historic_prices column", "from", c.from, "to", c.to)
	}
	return nil
}

// pendingRenames returns the renames whose old column still exists. It refuses
// to pick a side when both the old and the new column are present.
func pendingRenames(columns map[string]bool, candidates []columnRename) ([]columnRename, error) {
	var renames []columnRename
	for _, c := range candidates {
		if !columns[c.from] {
			continue
		}
		if columns[c.to] {
			return nil, fmt.Errorf("historic_prices has both %s and %s columns", c.from, c.to)
		}
		renames = append(renames, c)
	}
	return renames, nil
}

func historicPricesColumns(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM pragma_table_info('historic_prices')")
	if err != nil {
		return nil, fmt.Errorf("reading historic_prices columns: %w", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scanning historic_prices column: %w", err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading historic_prices columns: %w", err)
	}
	return columns, nil
}
