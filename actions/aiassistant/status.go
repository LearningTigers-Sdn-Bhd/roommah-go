package aiassistant

import (
	"context"
	"math"
	"strconv"
	"time"

	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type StatusSummary struct {
	HasKey             bool         `json:"hasKey"`
	MaskedKey          string       `json:"maskedKey"`
	KeyStatus          models.Badge `json:"keyStatus"`
	KeyCheckedAt       *time.Time   `json:"keyCheckedAt"`
	PlacesOn           int          `json:"placesOn"`
	PlacesTotal        int          `json:"placesTotal"`
	ChatAPIAllowed     bool         `json:"chatApiAllowed"`
	ChatAPIConnections int64        `json:"chatApiConnections"`
	SpentUSD           string       `json:"spentUsd"`
	CapUSD             *string      `json:"capUsd"`
	CapPercent         *int         `json:"capPercent"`
}

func BuildStatus(ctx context.Context, prop *models.Property) (StatusSummary, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return StatusSummary{}, err
	}
	hasKey := HasKey(&setting)
	placesOn, placesTotal, err := countPropertyPlaces(ctx, prop, hasKey)
	if err != nil {
		return StatusSummary{}, err
	}
	chatAPIAllowed, chatAPIConns, err := chatAPIStatus(ctx, prop)
	if err != nil {
		return StatusSummary{}, err
	}
	spentMicros, err := MonthlyUsageMicros(ctx, prop)
	if err != nil {
		return StatusSummary{}, err
	}

	return StatusSummary{
		HasKey:             hasKey,
		MaskedKey:          MaskKey(ctx, &setting),
		KeyStatus:          models.AIKeyBadge(hasKey, setting.AIKeyStatus),
		KeyCheckedAt:       setting.AIKeyCheckedAt,
		PlacesOn:           placesOn,
		PlacesTotal:        placesTotal,
		ChatAPIAllowed:     chatAPIAllowed,
		ChatAPIConnections: chatAPIConns,
		SpentUSD:           MicrosToUSD(spentMicros),
		CapUSD:             MicrosToDollars(setting.AIMonthlyCapMicros),
		CapPercent:         capPercent(spentMicros, setting.AIMonthlyCapMicros),
	}, nil
}

func countPropertyPlaces(ctx context.Context, prop *models.Property, hasKey bool) (int, int, error) {
	allowedScopes, err := ForProperty(ctx, prop)
	if err != nil {
		return 0, 0, err
	}
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return 0, 0, err
	}
	var on, total int
	for _, scope := range allowedScopes {
		if scope.Kind() != models.AIScopeKindPlace {
			continue
		}
		total++
		if hasKey && rows[scope].Enabled {
			on++
		}
	}
	return on, total, nil
}

func chatAPIStatus(ctx context.Context, prop *models.Property) (bool, int64, error) {
	allowed, err := IsAllowed(ctx, prop, models.AIScopeAPI)
	if err != nil || !allowed {
		return false, 0, err
	}
	count, err := CountActiveConnections(ctx, prop.ID)
	return true, count, err
}

func capPercent(spentMicros int64, capMicros *int64) *int {
	if capMicros == nil || *capMicros <= 0 {
		return nil
	}
	p := numeric.FromInt(spentMicros).Mul(numeric.FromInt(100)).Div(numeric.FromInt(*capMicros), 0)
	pct, err := strconv.Atoi(p.String())
	if err != nil {
		pct = math.MaxInt
	}
	return &pct
}
