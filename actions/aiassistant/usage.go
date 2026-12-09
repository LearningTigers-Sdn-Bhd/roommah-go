package aiassistant

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
	"app/notifications"
)

const NearCapWarningPercent int64 = 80

var ErrInvalidMonth = errors.New("Enter a valid month in YYYY-MM format.")

type ModelPrice struct {
	Input       numeric.Decimal
	CachedInput numeric.Decimal
	Output      numeric.Decimal
}

// Prices in US dollars per million tokens (equivalent to micros per token).
var ModelPrices = map[string]ModelPrice{
	"gpt-6-luna": {
		Input:       numeric.MustParse("0.10"),
		CachedInput: numeric.MustParse("0.01"),
		Output:      numeric.MustParse("0.50"),
	},
}

func TurnCostMicros(modelName string, inputTokens, cachedInputTokens, outputTokens int) int64 {
	price, ok := ModelPrices[modelName]
	if !ok {
		return 0
	}
	cached := max(0, cachedInputTokens)
	uncached := max(0, inputTokens-cached)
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
	outcome := deriveTurnOutcome(input.Outcome, input.Tools)
	cost := TurnCostMicros(input.Model, input.InputTokens, input.CachedInputTokens, input.OutputTokens)
	now := date.Now(ctx)

	turn, err := db.TransactionValue(ctx, func(ctx context.Context) (models.AITurn, error) {
		row := models.AITurn{
			PropertyID:        input.Thread.PropertyID,
			AIThreadID:        input.Thread.ID,
			Place:             input.Thread.Place,
			Language:          input.Thread.Language,
			Model:             input.Model,
			InputTokens:       max(0, input.InputTokens),
			OutputTokens:      max(0, input.OutputTokens),
			CachedInputTokens: max(0, input.CachedInputTokens),
			CostMicros:        cost,
			Outcome:           outcome,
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
	})
	if err != nil {
		return models.AITurn{}, err
	}

	if turn.CostMicros > 0 {
		if prop, err := model.Find[models.Property](ctx, turn.PropertyID); err == nil {
			if _, warnErr := WarnCapNearlyReached(ctx, &prop); warnErr != nil {
				return turn, warnErr
			}
		}
	}
	return turn, nil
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
	loc := time.UTC
	if setting != nil && setting.TimeZone != "" {
		if loaded, err := time.LoadLocation(setting.TimeZone); err == nil {
			loc = loaded
		}
	}

	var start time.Time
	trimmed := strings.TrimSpace(month)
	if trimmed == "" {
		nowLocal := date.Now(ctx).In(loc)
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
	startUTC, endUTC, _, err := MonthBounds(ctx, &setting, "")
	if err != nil {
		return 0, err
	}
	return db.SelectOne[int64](ctx, `
		select coalesce(sum(cost_micros), 0)
		from ai_turns
		where property_id = ? and created_at >= ? and created_at < ?
	`, prop.ID, startUTC, endUTC)
}

func CapReached(ctx context.Context, prop *models.Property) (bool, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil || setting.AIMonthlyCapMicros == nil {
		return false, err
	}
	spent, err := MonthlyUsageMicros(ctx, prop)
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

func WarnCapNearlyReached(ctx context.Context, prop *models.Property) (bool, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil || setting.AIMonthlyCapMicros == nil {
		return false, err
	}
	startUTC, _, _, err := MonthBounds(ctx, &setting, "")
	if err != nil {
		return false, err
	}
	if setting.AICapWarnedAt != nil && !setting.AICapWarnedAt.Before(startUTC) {
		return false, nil
	}
	spent, err := MonthlyUsageMicros(ctx, prop)
	if err != nil || spent*100 < *setting.AIMonthlyCapMicros*NearCapWarningPercent {
		return false, err
	}

	now := date.Now(ctx)
	res, err := db.Exec(ctx, `
		update property_settings
		set ai_cap_warned_at = ?, updated_at = ?
		where id = ? and (ai_cap_warned_at is null or ai_cap_warned_at < ?)
	`, now, now, setting.ID, startUTC)
	if err != nil {
		return false, err
	}
	claimed, err := res.RowsAffected()
	if err != nil || claimed != 1 {
		return false, err
	}
	return true, notifyNearCap(ctx, prop, spent, *setting.AIMonthlyCapMicros)
}

func notifyNearCap(ctx context.Context, prop *models.Property, spentMicros, capMicros int64) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermSettingsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	spentUSD := MicrosToUSD(spentMicros)
	capUSD := MicrosToUSD(capMicros)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "AI assistant monthly cap nearly reached",
		Body:         fmt.Sprintf("Estimated spend this month reached US$ %s of your US$ %s cap.", spentUSD, capUSD),
		ActionLabel:  "View AI usage",
		ActionURL:    "/p/" + prop.Code + "/settings/ai-assistant/usage",
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, nil, models.NotifAICapNearlyReached, recipients, payload, notifications.AICapNearlyReached{
		SpentUSD:          spentUSD,
		CapUSD:            capUSD,
		StaffEventPayload: payload,
	})
}
