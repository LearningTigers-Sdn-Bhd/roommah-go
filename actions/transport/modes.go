// Package transport holds boats and land transfers: settings, legs on stays, runs, boards and manifests.
package transport

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/feature"

	"app/features"
	"app/models"
)

// ErrNotFound marks a row of another property, of the wrong mode, or of a mode that is off. Handlers answer 404.
var ErrNotFound = errors.New("transport row not found")

// Refusal is an expected refusal with the form field it belongs to.
type Refusal struct {
	Code    string
	Field   string
	Message string
}

func (r *Refusal) Error() string { return r.Message }

func refuse(code, field, message string) error {
	return &Refusal{Code: code, Field: field, Message: message}
}

func flagFor(mode models.TransportMode) *feature.Flag[*models.Property, bool] {
	if mode == models.TransportBoat {
		return features.Boats
	}
	return features.LandTransfers
}

// ModeOn reports whether the property uses this mode.
func ModeOn(ctx context.Context, prop *models.Property, mode models.TransportMode) (bool, error) {
	if !mode.Valid() {
		return false, nil
	}
	return feature.For(prop).Active(ctx, flagFor(mode))
}

// Modes lists the modes the property uses, boats first.
func Modes(ctx context.Context, prop *models.Property) ([]models.TransportMode, error) {
	modes := []models.TransportMode{}
	for _, mode := range []models.TransportMode{models.TransportBoat, models.TransportRoad} {
		on, err := ModeOn(ctx, prop, mode)
		if err != nil {
			return nil, err
		}
		if on {
			modes = append(modes, mode)
		}
	}
	return modes, nil
}

func requireMode(ctx context.Context, prop *models.Property, mode models.TransportMode) error {
	on, err := ModeOn(ctx, prop, mode)
	if err != nil {
		return err
	}
	if !on {
		return ErrNotFound
	}
	return nil
}

var clockPattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// clock trims an HH:MM time and returns nil when it is empty. ok is false for a malformed time.
func clock(value *string) (*string, bool) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, true
	}
	trimmed := strings.TrimSpace(*value)
	if len(trimmed) == 8 && strings.HasSuffix(trimmed, ":00") {
		trimmed = trimmed[:5]
	}
	return &trimmed, clockPattern.MatchString(trimmed)
}

func trimmed(value *string, limit int) (*string, bool) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, true
	}
	out := strings.TrimSpace(*value)
	return &out, len([]rune(out)) <= limit
}

// legDate is the date a leg travels: the stay's arrival for in, its departure for out.
func legDate(stay models.Stay, direction models.TransportDirection) date.Date {
	if direction == models.DirectionIn {
		return stay.ArrivalDate
	}
	return stay.DepartureDate
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
