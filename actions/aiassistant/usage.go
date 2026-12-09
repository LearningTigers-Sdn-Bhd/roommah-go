package aiassistant

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrInvalidMonth = errors.New("Enter a valid month in YYYY-MM format.")

type modelPrice struct {
	Input       numeric.Decimal
	CachedInput numeric.Decimal
	Output      numeric.Decimal
}

// Prices in US dollars per million tokens (equivalent to micros per token).
var modelPrices = map[string]modelPrice{
	"gpt-6-luna": {
		Input:       numeric.MustParse("0.10"),
		CachedInput: numeric.MustParse("0.01"),
		Output:      numeric.MustParse("0.50"),
	},
}

func TurnCostMicros(modelName string, inputTokens, cachedInputTokens, outputTokens int) int64 {
	price, ok := modelPrices[modelName]
	if !ok {
		return 0
	}
	input := max(0, inputTokens)
	cached := min(input, max(0, cachedInputTokens))
	uncached := input - cached
	output := max(0, outputTokens)

	total := price.Input.Mul(numeric.FromInt(int64(uncached))).
		Add(price.CachedInput.Mul(numeric.FromInt(int64(cached)))).
		Add(price.Output.Mul(numeric.FromInt(int64(output)))).
		Round(0)

	micros, err := strconv.ParseInt(total.String(), 10, 64)
	if err != nil || micros < 0 {
		return 0
	}
	return micros
}

type ToolRunInput struct {
	Tool      models.AITool
	Succeeded bool
	SentQuote bool
}

type RecordTurnInput struct {
	Thread            models.AIThread
	Model             string
	InputTokens       int
	OutputTokens      int
	CachedInputTokens int
	DurationMs        int
	Tools             []ToolRunInput
	Outcome           *models.AIOutcome
	StayID            *int64
}

func RecordTurn(ctx context.Context, input RecordTurnInput) (models.AITurn, error) {
	now := date.Now(ctx)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.AITurn, error) {
		row, err := recordTurnTx(ctx, input, now)
		if err != nil || row.CostMicros == 0 {
			return row, err
		}
		return row, warnCapNearlyReachedTx(ctx, input.Thread.PropertyID, now)
	})
}

func recordTurnTx(ctx context.Context, input RecordTurnInput, now time.Time) (models.AITurn, error) {
	if input.StayID != nil {
		_, err := model.Query[models.Stay]().WhereEq("property_id", input.Thread.PropertyID).WhereEq("id", *input.StayID).First(ctx)
		if err != nil {
			return models.AITurn{}, err
		}
	}
	return insertTurn(ctx, input, now)
}

func insertTurn(ctx context.Context, input RecordTurnInput, now time.Time) (models.AITurn, error) {
	inputTokens := max(0, input.InputTokens)
	cachedTokens := min(inputTokens, max(0, input.CachedInputTokens))
	row := models.AITurn{
		PropertyID:        input.Thread.PropertyID,
		AIThreadID:        input.Thread.ID,
		Model:             input.Model,
		InputTokens:       inputTokens,
		OutputTokens:      max(0, input.OutputTokens),
		CachedInputTokens: cachedTokens,
		CostMicros:        TurnCostMicros(input.Model, inputTokens, cachedTokens, input.OutputTokens),
		Outcome:           deriveTurnOutcome(input.Outcome, input.Tools),
		DurationMs:        max(0, input.DurationMs),
		StayID:            input.StayID,
		CreatedAt:         now,
	}
	if err := model.Create(ctx, &row); err != nil {
		return models.AITurn{}, err
	}
	for _, t := range input.Tools {
		toolRow := models.AITurnTool{AITurnID: row.ID, Tool: t.Tool, Succeeded: t.Succeeded}
		if err := model.Create(ctx, &toolRow); err != nil {
			return models.AITurn{}, err
		}
	}
	return row, nil
}

func deriveTurnOutcome(explicit *models.AIOutcome, tools []ToolRunInput) models.AIOutcome {
	if explicit != nil {
		return *explicit
	}
	var handedOver, sentQuote bool
	for _, t := range tools {
		if !t.Succeeded {
			return models.AIOutcomeFailed
		}
		if t.Tool == models.AIToolHandOver {
			handedOver = true
		}
		if t.Tool == models.AIToolSendQuoteLink && t.SentQuote {
			sentQuote = true
		}
	}
	if handedOver {
		return models.AIOutcomeEscalated
	}
	if sentQuote {
		return models.AIOutcomeQuoteSent
	}
	return models.AIOutcomeAnswered
}

func MonthBounds(ctx context.Context, setting *models.PropertySetting, month string) (time.Time, time.Time, string, error) {
	return monthBounds(date.Now(ctx), setting, month)
}

func monthBounds(now time.Time, setting *models.PropertySetting, month string) (time.Time, time.Time, string, error) {
	loc := time.UTC
	if setting != nil && setting.TimeZone != "" {
		if loaded, err := time.LoadLocation(setting.TimeZone); err == nil {
			loc = loaded
		}
	}

	var start time.Time
	trimmed := strings.TrimSpace(month)
	if trimmed == "" {
		nowLocal := now.In(loc)
		start = time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, loc)
	} else {
		parsed, err := time.ParseInLocation("2006-01", trimmed, loc)
		if err != nil || parsed.Format("2006-01") != trimmed {
			return time.Time{}, time.Time{}, "", ErrInvalidMonth
		}
		start = time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, loc)
	}

	end := start.AddDate(0, 1, 0)
	return start.UTC(), end.UTC(), start.Format("2006-01"), nil
}

func MonthlyUsageMicros(ctx context.Context, prop *models.Property) (int64, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return 0, err
	}
	return usageMicros(ctx, &setting, date.Now(ctx))
}

func usageMicros(ctx context.Context, setting *models.PropertySetting, now time.Time) (int64, error) {
	startUTC, endUTC, _, err := monthBounds(now, setting, "")
	if err != nil {
		return 0, err
	}
	return db.SelectOne[int64](ctx, `
		select coalesce(sum(cost_micros), 0)
		from ai_turns
		where property_id = ? and created_at >= ? and created_at < ?
	`, setting.PropertyID, startUTC, endUTC)
}

func CapReached(ctx context.Context, prop *models.Property) (bool, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil || setting.AIMonthlyCapMicros == nil {
		return false, err
	}
	spent, err := usageMicros(ctx, &setting, date.Now(ctx))
	if err != nil {
		return false, err
	}
	return spent >= *setting.AIMonthlyCapMicros, nil
}

func BlockedOutcome(ctx context.Context, prop *models.Property) (*models.AIOutcome, error) {
	reached, err := CapReached(ctx, prop)
	if err != nil {
		return nil, err
	}
	if reached {
		return new(models.AIOutcomeCapReached), nil
	}
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	if setting.AIKeyStatus != nil && *setting.AIKeyStatus == models.AIKeyFailing {
		return new(models.AIOutcomeFailed), nil
	}
	return nil, nil
}
