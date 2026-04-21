package postgres

import (
	"context"
	"dora-dev-test/data"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

type DataStore struct {
	conn *pgx.Conn
}

func (d DataStore) SaveTick(ctx context.Context, tick data.Tick) error {
	// TODO implement me
	panic("implement me")
}

func (d DataStore) GetTicks(ctx context.Context, assetID string, from, to *int64, offset, limit int) ([]data.Tick, error) {
	// TODO implement me
	panic("implement me")
}

func (d DataStore) SaveCandle(ctx context.Context, candle data.Candle) error {
	// TODO implement me
	panic("implement me")
}

func (d DataStore) GetCandles(ctx context.Context, candleID string, from, to *int64, granularity time.Duration, offset, limit int) ([]data.Candle, error) {
	// TODO implement me
	panic("implement me")
}

func NewDataStore() (DataStore, error) {
	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return DataStore{}, fmt.Errorf("Unable to connect to database: %v\n", err)
	}

	if err := initSchema(conn); err != nil {
		return DataStore{}, fmt.Errorf("can't initialize db: %w", err)
	}

	return DataStore{conn: conn}, nil
}
