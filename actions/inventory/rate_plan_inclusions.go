package inventory

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrInclusionGuestsRequired     = errors.New("guests_required")
	ErrInclusionExceedsNightAmount = errors.New("exceeds_night_amount")
	ErrInclusionStale              = errors.New("The rate plan, charge items or meal periods changed. Reload the page and try again.")
	ErrInclusionInvalid            = errors.New("Enter valid inclusion details.")
)

type InclusionInput struct {
	ID              *int64                `json:"id"`
	ChargeItemID    int64                 `json:"charge_item_id"`
	MealPeriodID    *int64                `json:"meal_period_id"`
	ChargingUnit    models.ChargingUnit   `json:"charging_unit"`
	Quantity        int                   `json:"quantity"`
	AllocatedAmount numeric.Decimal       `json:"allocated_amount"`
	StartsOn        models.InclusionStart `json:"starts_on"`
	EndsOn          models.InclusionEnd   `json:"ends_on"`
}

type InclusionLine struct {
	InclusionID  int64           `json:"inclusion_id"`
	ChargeItemID int64           `json:"charge_item_id"`
	Amount       numeric.Decimal `json:"amount"`
}

type InclusionSplit struct {
	Room  numeric.Decimal
	Lines []InclusionLine
}

func AllocateInclusions(nightAmount numeric.Decimal, inclusions []models.RatePlanInclusion, guests int, firstNight bool) (InclusionSplit, error) {
	if guests < 1 {
		return InclusionSplit{}, ErrInclusionGuestsRequired
	}
	lines := inclusionLines(inclusions, guests, firstNight)
	room := nightAmount.Round(2)
	for _, line := range lines {
		room = room.Sub(line.Amount).Round(2)
	}
	if room.Sign() < 0 {
		return InclusionSplit{}, ErrInclusionExceedsNightAmount
	}
	return InclusionSplit{Room: room, Lines: lines}, nil
}

func InclusionTotal(inclusions []models.RatePlanInclusion, guests int, firstNight bool) numeric.Decimal {
	total := numeric.MustParse("0.00")
	for _, line := range inclusionLines(inclusions, guests, firstNight) {
		total = total.Add(line.Amount).Round(2)
	}
	return total
}

func inclusionLines(inclusions []models.RatePlanInclusion, guests int, firstNight bool) []InclusionLine {
	lines := make([]InclusionLine, 0, len(inclusions))
	for _, inc := range inclusions {
		if !firstNight && inclusionPostsOnce(inc.ChargingUnit) {
			continue
		}
		mult := int64(inc.Quantity * inclusionUnitCount(inc.ChargingUnit, guests))
		amount := inc.AllocatedAmount.Round(2).Mul(numeric.FromInt(mult)).Round(2)
		if amount.IsZero() {
			continue
		}
		lines = append(lines, InclusionLine{
			InclusionID:  inc.ID,
			ChargeItemID: inc.ChargeItemID,
			Amount:       amount,
		})
	}
	return lines
}

func inclusionPostsOnce(unit models.ChargingUnit) bool {
	return unit == models.ChargingPerItem || unit == models.ChargingPerStay || unit == models.ChargingPerGuest
}

func inclusionUnitCount(unit models.ChargingUnit, guests int) int {
	if unit == models.ChargingPerGuest || unit == models.ChargingPerGuestNight {
		return guests
	}
	return 1
}

func RatePlanInclusions(ctx context.Context, propertyID, planID int64) ([]models.RatePlanInclusion, error) {
	return model.Query[models.RatePlanInclusion]().
		WhereEq("property_id", propertyID).
		WhereEq("rate_plan_id", planID).
		With("charge_item", "meal_period").
		OrderBy("position").
		OrderBy("id").
		Get(ctx)
}

func PropertyMealInclusions(ctx context.Context, propertyID int64) (map[int64][]models.MealInclusion, error) {
	type mealIncRow struct {
		RatePlanID int64                 `db:"rate_plan_id"`
		PeriodID   int64                 `db:"meal_period_id"`
		StartsAt   string                `db:"starts_at"`
		EndsAt     string                `db:"ends_at"`
		StartsOn   models.InclusionStart `db:"starts_on"`
		EndsOn     models.InclusionEnd   `db:"ends_on"`
	}
	rows, err := db.Select[mealIncRow](ctx, `
		select rpi.rate_plan_id, rpi.meal_period_id, mp.starts_at, mp.ends_at, rpi.starts_on, rpi.ends_on
		from rate_plan_inclusions rpi
		join rate_plans rp on rp.id = rpi.rate_plan_id and rp.property_id = rpi.property_id
		join meal_periods mp on mp.id = rpi.meal_period_id and mp.property_id = rpi.property_id
		where rpi.property_id = ? and rpi.meal_period_id is not null
		order by rpi.rate_plan_id, rpi.position, rpi.id
	`, propertyID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]models.MealInclusion)
	for _, r := range rows {
		out[r.RatePlanID] = append(out[r.RatePlanID], models.MealInclusion{
			MealPeriodID:       r.PeriodID,
			MealPeriodStartsAt: r.StartsAt,
			MealPeriodEndsAt:   r.EndsAt,
			StartsOn:           r.StartsOn,
			EndsOn:             r.EndsOn,
		})
	}
	return out, nil
}

func SaveRatePlanInclusions(ctx context.Context, prop *models.Property, actor *models.User, planID int64, items []InclusionInput) ([]models.RatePlanInclusion, error) {
	if err := validateInclusionInputs(items); err != nil {
		return nil, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.RatePlanInclusion, error) {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return nil, err
		}
		if plan.IsArchived() {
			return nil, ErrInclusionStale
		}
		changed, err := syncRatePlanInclusionsTx(ctx, prop.ID, plan.ID, items)
		if err != nil {
			return nil, err
		}
		if changed {
			if err := core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.inclusions_updated", "rate_plan", plan.ID, nil); err != nil {
				return nil, err
			}
		}
		return RatePlanInclusions(ctx, prop.ID, plan.ID)
	})
}

func validateInclusionInputs(items []InclusionInput) error {
	for _, item := range items {
		if item.ChargeItemID < 1 || !models.IsValidChargingUnit(item.ChargingUnit) || item.Quantity < 1 {
			return ErrInclusionInvalid
		}
		if item.AllocatedAmount.Sign() < 0 || !item.AllocatedAmount.Equal(item.AllocatedAmount.Round(2)) {
			return ErrInclusionInvalid
		}
		if !item.StartsOn.IsValid() || !item.EndsOn.IsValid() {
			return ErrInclusionInvalid
		}
	}
	return nil
}

func syncRatePlanInclusionsTx(ctx context.Context, propertyID, planID int64, items []InclusionInput) (bool, error) {
	existing, err := model.Query[models.RatePlanInclusion]().WhereEq("property_id", propertyID).WhereEq("rate_plan_id", planID).Get(ctx)
	if err != nil {
		return false, err
	}
	byID := make(map[int64]models.RatePlanInclusion, len(existing))
	for _, row := range existing {
		byID[row.ID] = row
	}
	chargeItems, mealPeriods, err := loadInclusionRefs(ctx, propertyID)
	if err != nil {
		return false, err
	}
	kept := make(map[int64]bool, len(items))
	changed := false
	for pos, input := range items {
		row, err := resolveInclusionRow(byID, chargeItems, mealPeriods, input)
		if err != nil {
			return false, err
		}
		if row != nil {
			kept[row.ID] = true
		}
		rowChanged, err := upsertInclusionRow(ctx, propertyID, planID, pos, row, input)
		if err != nil {
			return false, err
		}
		changed = changed || rowChanged
	}
	for _, row := range existing {
		if !kept[row.ID] {
			if _, err := db.Exec(ctx, "delete from rate_plan_inclusions where id = ? and rate_plan_id = ?", row.ID, planID); err != nil {
				return false, err
			}
			changed = true
		}
	}
	return changed, nil
}

func loadInclusionRefs(ctx context.Context, propertyID int64) (map[int64]models.ChargeItem, map[int64]models.MealPeriod, error) {
	items, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	periods, err := model.Query[models.MealPeriod]().WhereEq("property_id", propertyID).Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	ciMap := make(map[int64]models.ChargeItem, len(items))
	for _, c := range items {
		ciMap[c.ID] = c
	}
	mpMap := make(map[int64]models.MealPeriod, len(periods))
	for _, p := range periods {
		mpMap[p.ID] = p
	}
	return ciMap, mpMap, nil
}

func resolveInclusionRow(
	existing map[int64]models.RatePlanInclusion,
	chargeItems map[int64]models.ChargeItem,
	mealPeriods map[int64]models.MealPeriod,
	input InclusionInput,
) (*models.RatePlanInclusion, error) {
	var row *models.RatePlanInclusion
	if input.ID != nil {
		found, ok := existing[*input.ID]
		if !ok {
			return nil, ErrInclusionStale
		}
		row = &found
	}
	ci, ok := chargeItems[input.ChargeItemID]
	if !ok || (!ci.Active && (row == nil || row.ChargeItemID != ci.ID)) {
		return nil, ErrInclusionStale
	}
	if input.MealPeriodID != nil {
		mp, ok := mealPeriods[*input.MealPeriodID]
		if !ok || (!mp.Active && (row == nil || row.MealPeriodID == nil || *row.MealPeriodID != mp.ID)) {
			return nil, ErrInclusionStale
		}
	}
	return row, nil
}

func upsertInclusionRow(ctx context.Context, propertyID, planID int64, pos int, existing *models.RatePlanInclusion, input InclusionInput) (bool, error) {
	amt := input.AllocatedAmount.Round(2)
	if existing == nil {
		rec := models.RatePlanInclusion{
			PropertyID: propertyID, RatePlanID: planID, ChargeItemID: input.ChargeItemID, MealPeriodID: input.MealPeriodID,
			ChargingUnit: input.ChargingUnit, Quantity: input.Quantity, AllocatedAmount: amt,
			StartsOn: input.StartsOn, EndsOn: input.EndsOn, Position: pos,
		}
		return true, model.Create(ctx, &rec)
	}
	if inclusionMatches(*existing, input, amt, pos) {
		return false, nil
	}
	existing.ChargeItemID, existing.MealPeriodID = input.ChargeItemID, input.MealPeriodID
	existing.ChargingUnit, existing.Quantity, existing.AllocatedAmount = input.ChargingUnit, input.Quantity, amt
	existing.StartsOn, existing.EndsOn, existing.Position = input.StartsOn, input.EndsOn, pos
	return true, model.Save(ctx, existing)
}

func inclusionMatches(row models.RatePlanInclusion, input InclusionInput, amt numeric.Decimal, pos int) bool {
	return row.ChargeItemID == input.ChargeItemID &&
		equalInt64Ptr(row.MealPeriodID, input.MealPeriodID) &&
		row.ChargingUnit == input.ChargingUnit &&
		row.Quantity == input.Quantity &&
		row.AllocatedAmount.Round(2).Equal(amt) &&
		row.StartsOn == input.StartsOn &&
		row.EndsOn == input.EndsOn &&
		row.Position == pos
}

func equalInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
