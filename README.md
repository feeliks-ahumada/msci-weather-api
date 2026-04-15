# Weather Events API

A production-ready Go REST API that accepts, validates, and persists weather observation events into PostgreSQL.

---

## Architecture

```
main.go
└── internal/
    ├── config/        – environment configuration
    ├── database/      – PostgreSQL connection + auto-migration
    ├── model/         – domain types (WeatherEvent, inputs, filters)
    ├── repository/    – SQL queries (Create, GetByID, List)
    ├── validation/    – field-level validation rules
    └── handler/       – HTTP handlers + middleware
```

---

## Quick Start

### With Docker Compose (recommended)

```bash
docker compose up --build
```

This spins up PostgreSQL and the API server. The database schema is created automatically on startup.

### Locally (requires a running Postgres instance)

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/weather_events?sslmode=disable"
go run ./main.go
```

---

## Environment Variables

| Variable       | Default                                                              | Description            |
|----------------|----------------------------------------------------------------------|------------------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/weather_events?sslmode=disable` | PostgreSQL DSN |
| `PORT`         | `8080`                                                               | HTTP listen port       |

---

## REST API

### `POST /api/v1/events` — Submit a weather event

**Request body**

```json
{
  "time":         "2024-06-15T14:30:00Z",
  "municipality": "Monterrey",
  "temperature":  28.5,
  "conditions":   "clear"
}
```

| Field          | Type    | Required | Rules                                          |
|----------------|---------|----------|------------------------------------------------|
| `time`         | string  | ✓        | RFC 3339 timestamp; cannot be in the future    |
| `municipality` | string  | ✓        | 1–255 characters                               |
| `temperature`  | number  | ✓        | Between −90 and 60 (°C)                        |
| `conditions`   | string  | ✓        | One of the accepted values (see below)         |

**Accepted `conditions` values**

`clear`, `cloudy`, `partly cloudy`, `overcast`, `rain`, `drizzle`, `thunderstorm`,
`snow`, `sleet`, `hail`, `fog`, `mist`, `haze`, `windy`, `dust`, `smoke`,
`tornado`, `hurricane`

**Response — 201 Created**

```json
{
  "data": {
    "id": 1,
    "time": "2024-06-15T14:30:00Z",
    "municipality": "Monterrey",
    "temperature": 28.5,
    "conditions": "clear",
    "created_at": "2024-06-15T14:35:00Z"
  }
}
```

**Response — 422 Unprocessable Entity** (validation failure)

```json
{
  "error": "validation failed",
  "validation_errors": [
    { "field": "temperature", "message": "must be between -90 and 60 (°C)" }
  ]
}
```

---

### `GET /api/v1/events` — List events

Query parameters:

| Parameter      | Type   | Default | Description                   |
|----------------|--------|---------|-------------------------------|
| `municipality` | string | –       | Filter by municipality (case-insensitive) |
| `limit`        | int    | 20      | Page size (max 100)           |
| `offset`       | int    | 0       | Pagination offset             |

**Response — 200 OK**

```json
{
  "data": [ /* array of WeatherEvent objects */ ],
  "count": 3
}
```

---

### `GET /api/v1/events/{id}` — Get a single event

**Response — 200 OK**

```json
{
  "data": {
    "id": 1,
    "time": "2024-06-15T14:30:00Z",
    "municipality": "Monterrey",
    "temperature": 28.5,
    "conditions": "clear",
    "created_at": "2024-06-15T14:35:00Z"
  }
}
```

**Response — 404 Not Found**

```json
{ "error": "event not found" }
```

---

### `GET /health` — Health check

```json
{ "status": "ok" }
```

---

## Example curl calls

```bash
# Submit an event
curl -s -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "time": "2024-06-15T14:30:00Z",
    "municipality": "Monterrey",
    "temperature": 28.5,
    "conditions": "clear"
  }' | jq

# List events
curl -s "http://localhost:8080/api/v1/events?limit=5" | jq

# Filter by municipality
curl -s "http://localhost:8080/api/v1/events?municipality=Monterrey" | jq

# Get a single event
curl -s http://localhost:8080/api/v1/events/1 | jq

# Health check
curl -s http://localhost:8080/health
```

---

## Database schema

```sql
CREATE TABLE weather_events (
  id            BIGSERIAL PRIMARY KEY,
  event_time    TIMESTAMPTZ   NOT NULL,
  municipality  VARCHAR(255)  NOT NULL,
  temperature   NUMERIC(6,2)  NOT NULL,
  conditions    VARCHAR(100)  NOT NULL,
  created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_weather_events_municipality ON weather_events(municipality);
CREATE INDEX idx_weather_events_event_time   ON weather_events(event_time DESC);
```

The schema is applied automatically when the server starts (idempotent `CREATE TABLE IF NOT EXISTS`).

---

## Running tests

```bash
go test ./...
```