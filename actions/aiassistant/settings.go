package aiassistant

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const (
	DefaultHandoverMessage = "Good question! I've passed this to our team so they can help you personally. You can also contact them directly."
	microsPerDollar        = int64(1_000_000)
)

var ErrInvalidCap = errors.New("Enter a monthly cap of at least 0.01 USD, or leave blank for no cap.")

func HandoverMessageFor(setting *models.PropertySetting) string {
	if setting != nil && setting.AIHandoverMessage != nil && strings.TrimSpace(*setting.AIHandoverMessage) != "" {
		return *setting.AIHandoverMessage
	}
	return DefaultHandoverMessage
}

func SaveHandoverMessage(ctx context.Context, actor *models.User, prop *models.Property, raw *string) (bool, error) {
	next := core.TrimOptional(raw)
	var changed bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return err
		}
		if equalOptionalString(setting.AIHandoverMessage, next) {
			return nil
		}
		if err := model.Update(ctx, &setting, db.Values{"ai_handover_message": next}); err != nil {
			return err
		}
		changed = true
		return core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.handover-message-saved", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
		})
	})
	return changed, err
}

func CapToMicros(raw string) (*int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	dec, err := numeric.Parse(trimmed)
	if err != nil || dec.Cmp(numeric.New(1, 2)) < 0 || !dec.Equal(dec.Round(2)) {
		return nil, ErrInvalidCap
	}
	scaled := dec.Mul(numeric.FromInt(microsPerDollar)).Round(0)
	micros, err := strconv.ParseInt(scaled.String(), 10, 64)
	if err != nil || micros <= 0 {
		return nil, ErrInvalidCap
	}
	return &micros, nil
}

func MicrosToDollars(micros *int64) *string {
	if micros == nil {
		return nil
	}
	v := MicrosToUSD(*micros)
	return &v
}

func MicrosToUSD(micros int64) string {
	return numeric.New(micros, 6).Round(2).String()
}

func SetMonthlyCap(ctx context.Context, actor *models.User, prop *models.Property, capMicros *int64) (bool, error) {
	if capMicros != nil && *capMicros <= 0 {
		return false, ErrInvalidCap
	}
	var changed bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return err
		}
		if equalOptionalInt64(setting.AIMonthlyCapMicros, capMicros) {
			return nil
		}
		previous := setting.AIMonthlyCapMicros
		if err := model.Update(ctx, &setting, db.Values{"ai_monthly_cap_micros": capMicros}); err != nil {
			return err
		}
		changed = true
		return core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.cap-set", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
			"from":        previous,
			"to":          capMicros,
		})
	})
	return changed, err
}

func equalOptionalString(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func equalOptionalInt64(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
