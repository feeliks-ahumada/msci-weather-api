package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"weather-api/internal/model"
	"weather-api/internal/validation"
)

// weatherRepo is the interface the handler needs from the repository.
type weatherRepo interface {
	Create(ctx context.Context, in model.CreateWeatherEventInput) (*model.WeatherEvent, error)
	GetByID(ctx context.Context, id int64) (*model.WeatherEvent, error)
	List(ctx context.Context, f model.ListFilter) ([]model.WeatherEvent, error)
}

type WeatherHandler struct {
	repo weatherRepo
}

func NewWeatherHandler(repo weatherRepo) *WeatherHandler {
	return &WeatherHandler{repo: repo}
}

// ── request / response types ──────────────────────────────────────────────────

type createEventRequest struct {
	Time         string  `json:"time"`
	Municipality string  `json:"municipality"`
	Temperature  float64 `json:"temperature"`
	Conditions   string  `json:"conditions"`
}

type errorResponse struct {
	Error            string                       `json:"error"`
	ValidationErrors []validation.ValidationError `json:"validation_errors,omitempty"`
}

type successResponse struct {
	Data any `json:"data"`
}

type listResponse struct {
	Data  any `json:"data"`
	Count int `json:"count"`
}

// ── handlers ──────────────────────────────────────────────────────────────────

// POST /api/v1/events
func (h *WeatherHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	// Parse the event time (accept RFC 3339 or RFC 3339 Nano).
	var eventTime time.Time
	var parseErr error
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		eventTime, parseErr = time.Parse(layout, req.Time)
		if parseErr == nil {
			break
		}
	}
	if parseErr != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "field 'time' must be a valid RFC 3339 timestamp (e.g. 2024-06-15T14:30:00Z)",
		})
		return
	}

	// Validate all fields together.
	if errs := validation.ValidateCreateEvent(eventTime, req.Municipality, req.Temperature, req.Conditions); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:            "validation failed",
			ValidationErrors: errs,
		})
		return
	}

	event, err := h.repo.Create(r.Context(), model.CreateWeatherEventInput{
		EventTime:    eventTime,
		Municipality: strings.TrimSpace(req.Municipality),
		Temperature:  req.Temperature,
		Conditions:   strings.ToLower(strings.TrimSpace(req.Conditions)),
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to persist event"})
		return
	}

	writeJSON(w, http.StatusCreated, successResponse{Data: event})
}

// GET /api/v1/events?municipality=...&limit=...&offset=...
func (h *WeatherHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	events, err := h.repo.List(r.Context(), model.ListFilter{
		Municipality: q.Get("municipality"),
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to retrieve events"})
		return
	}

	if events == nil {
		events = []model.WeatherEvent{}
	}
	writeJSON(w, http.StatusOK, listResponse{Data: events, Count: len(events)})
}

// GET /api/v1/events/{id}
func (h *WeatherHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "id must be a positive integer"})
		return
	}

	event, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to retrieve event"})
		return
	}
	if event == nil {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "event not found"})
		return
	}

	writeJSON(w, http.StatusOK, successResponse{Data: event})
}

// GET /health
func (h *WeatherHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── helper ────────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
