package validation

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// ValidConditions is the set of accepted weather condition strings.
var ValidConditions = map[string]bool{
	"clear":         true,
	"cloudy":        true,
	"partly cloudy": true,
	"overcast":      true,
	"rain":          true,
	"drizzle":       true,
	"thunderstorm":  true,
	"snow":          true,
	"sleet":         true,
	"hail":          true,
	"fog":           true,
	"mist":          true,
	"haze":          true,
	"windy":         true,
	"dust":          true,
	"smoke":         true,
	"tornado":       true,
	"hurricane":     true,
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func ValidateCreateEvent(eventTime time.Time, municipality string, temperature float64, conditions string) []ValidationError {
	var errs []ValidationError

	// time
	if eventTime.IsZero() {
		errs = append(errs, ValidationError{Field: "time", Message: "is required"})
	} else if eventTime.After(time.Now().Add(10 * time.Minute)) {
		errs = append(errs, ValidationError{Field: "time", Message: "cannot be in the future"})
	}

	// municipality
	municipality = strings.TrimSpace(municipality)
	if municipality == "" {
		errs = append(errs, ValidationError{Field: "municipality", Message: "is required"})
	} else if utf8.RuneCountInString(municipality) > 255 {
		errs = append(errs, ValidationError{Field: "municipality", Message: "must be 255 characters or fewer"})
	}

	// temperature (–90 °C to 60 °C covers any recorded Earth temperature)
	if temperature < -90 || temperature > 60 {
		errs = append(errs, ValidationError{Field: "temperature", Message: "must be between -90 and 60 (°C)"})
	}

	// conditions
	normalized := strings.ToLower(strings.TrimSpace(conditions))
	if normalized == "" {
		errs = append(errs, ValidationError{Field: "conditions", Message: "is required"})
	} else if !ValidConditions[normalized] {
		valid := make([]string, 0, len(ValidConditions))
		for k := range ValidConditions {
			valid = append(valid, k)
		}
		errs = append(errs, ValidationError{Field: "conditions", Message: "must be one of the accepted weather condition values"})
	}

	return errs
}

var ErrNotFound = errors.New("not found")
