package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	ticksTableDDL = `
		CREATE TABLE IF NOT EXISTS ticks
			asset_id VARCHAR,
			time TIMESTAMPTZ,
			last_price DOUBLE PRECISION,
			last_size DOUBLE PRECISION,
			best_bid DOUBLE PRECISION,
			best_ask DOUBLE PRECISION
	`
	ticksAssetIDIndexDDL = "CREATE INDEX IF NOT EXISTS ticks_asset_id_idx ON ticks (asset_id)"
	ticksTimeIndexDDL    = "CREATE INDEX IF NOT EXISTS ticks_time_idx ON ticks (time)"
)

var ddls = []string{
	ticksTableDDL,
	ticksAssetIDIndexDDL,
	ticksTimeIndexDDL,
}

func initSchema(conn *pgx.Conn) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	// TODO: handle commit err
	defer tx.Commit(ctx)

	for _, ddl := range ddls {
		if _, err := tx.Exec(ctx, ddl); err != nil {
			// TODO: check error
			tx.Rollback(ctx)
			return fmt.Errorf("error executing ddl %s: %w", ddl, err)
		}
	}

	return nil
}
