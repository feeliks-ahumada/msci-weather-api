package repository

import (
	"context"
	"database/sql"
	"fmt"

	"weather-api/internal/model"
)

type WeatherEventRepository struct {
	db *sql.DB
}

func NewWeatherEventRepository(db *sql.DB) *WeatherEventRepository {
	return &WeatherEventRepository{db: db}
}

func (r *WeatherEventRepository) Create(ctx context.Context, in model.CreateWeatherEventInput) (*model.WeatherEvent, error) {
	const q = `
		INSERT INTO weather_events (event_time, municipality, temperature, conditions)
		VALUES ($1, $2, $3, $4)
		RETURNING id, event_time, municipality, temperature, conditions, created_at`

	row := r.db.QueryRowContext(ctx, q,
		in.EventTime, in.Municipality, in.Temperature, in.Conditions,
	)

	var e model.WeatherEvent
	if err := row.Scan(&e.ID, &e.EventTime, &e.Municipality, &e.Temperature, &e.Conditions, &e.CreatedAt); err != nil {
		return nil, fmt.Errorf("insert weather event: %w", err)
	}
	return &e, nil
}

func (r *WeatherEventRepository) GetByID(ctx context.Context, id int64) (*model.WeatherEvent, error) {
	const q = `
		SELECT id, event_time, municipality, temperature, conditions, created_at
		FROM weather_events
		WHERE id = $1`

	var e model.WeatherEvent
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&e.ID, &e.EventTime, &e.Municipality, &e.Temperature, &e.Conditions, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get weather event: %w", err)
	}
	return &e, nil
}

func (r *WeatherEventRepository) List(ctx context.Context, f model.ListFilter) ([]model.WeatherEvent, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}

	args := []any{f.Limit, f.Offset}
	where := ""
	if f.Municipality != "" {
		where = "WHERE LOWER(municipality) = LOWER($3)"
		args = append(args, f.Municipality)
	}

	q := fmt.Sprintf(`
		SELECT id, event_time, municipality, temperature, conditions, created_at
		FROM weather_events
		%s
		ORDER BY event_time DESC
		LIMIT $1 OFFSET $2`, where)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list weather events: %w", err)
	}
	defer rows.Close()

	var events []model.WeatherEvent
	for rows.Next() {
		var e model.WeatherEvent
		if err := rows.Scan(&e.ID, &e.EventTime, &e.Municipality, &e.Temperature, &e.Conditions, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
