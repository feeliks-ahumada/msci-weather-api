package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

func Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return db, nil
}

func Migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS weather_events (
			id            BIGSERIAL PRIMARY KEY,
			event_time    TIMESTAMPTZ        NOT NULL,
			municipality  VARCHAR(255)       NOT NULL,
			temperature   NUMERIC(6, 2)      NOT NULL,
			conditions    VARCHAR(100)       NOT NULL,
			created_at    TIMESTAMPTZ        NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_weather_events_municipality
			ON weather_events(municipality);

		CREATE INDEX IF NOT EXISTS idx_weather_events_event_time
			ON weather_events(event_time DESC);

		ALTER TABLE weather_events REPLICA IDENTITY FULL;
	`)
	return err
}
