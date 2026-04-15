package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"weather-api/internal/handler"
	"weather-api/internal/model"
)

// ── in-memory stub ────────────────────────────────────────────────────────────

type stubRepo struct {
	events []model.WeatherEvent
	nextID int64
}

func (s *stubRepo) Create(_ context.Context, in model.CreateWeatherEventInput) (*model.WeatherEvent, error) {
	s.nextID++
	e := model.WeatherEvent{
		ID:           s.nextID,
		EventTime:    in.EventTime,
		Municipality: in.Municipality,
		Temperature:  in.Temperature,
		Conditions:   in.Conditions,
		CreatedAt:    time.Now(),
	}
	s.events = append(s.events, e)
	return &e, nil
}

func (s *stubRepo) GetByID(_ context.Context, id int64) (*model.WeatherEvent, error) {
	for _, e := range s.events {
		if e.ID == id {
			return &e, nil
		}
	}
	return nil, nil
}

func (s *stubRepo) List(_ context.Context, _ model.ListFilter) ([]model.WeatherEvent, error) {
	return s.events, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func newHandler() (*handler.WeatherHandler, *stubRepo) {
	repo := &stubRepo{}
	return handler.NewWeatherHandler(repo), repo
}

func post(t *testing.T, h http.Handler, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestCreateEvent_Valid(t *testing.T) {
	h, _ := newHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/events", h.CreateEvent)

	rr := post(t, mux, map[string]any{
		"time":         time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
		"municipality": "Monterrey",
		"temperature":  22.5,
		"conditions":   "clear",
	})

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body)
	}
}

func TestCreateEvent_InvalidCondition(t *testing.T) {
	h, _ := newHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/events", h.CreateEvent)

	rr := post(t, mux, map[string]any{
		"time":         time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
		"municipality": "Monterrey",
		"temperature":  22.5,
		"conditions":   "flying_pigs",
	})

	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rr.Code)
	}
}

func TestCreateEvent_FutureTime(t *testing.T) {
	h, _ := newHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/events", h.CreateEvent)

	rr := post(t, mux, map[string]any{
		"time":         time.Now().Add(1 * time.Hour).Format(time.RFC3339),
		"municipality": "Monterrey",
		"temperature":  22.5,
		"conditions":   "clear",
	})

	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rr.Code)
	}
}

func TestCreateEvent_MissingFields(t *testing.T) {
	h, _ := newHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/events", h.CreateEvent)

	rr := post(t, mux, map[string]any{})
	if rr.Code != http.StatusBadRequest {
		// time field missing → bad request (parse failure)
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestHealth(t *testing.T) {
	h, _ := newHandler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	h.Health(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}
