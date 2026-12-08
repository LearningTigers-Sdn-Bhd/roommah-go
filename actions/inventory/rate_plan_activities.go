package inventory

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrPackageActivityNotPackage = errors.New("Package activities are only available on active package plans.")
	ErrPackageActivityStale      = errors.New("The package plan or charge items changed. Reload the page and try again.")
	ErrPackageActivityInvalid    = errors.New("Enter a valid activity name, stay day (0–60), and optional time window.")
	activityClockPattern         = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

type PackageActivityInput struct {
	ID                *int64  `json:"id"`
	ChargeItemID      int64   `json:"charge_item_id"`
	Name              string  `json:"name"`
	StartsAt          *string `json:"starts_at"`
	EndsAt            *string `json:"ends_at"`
	DayOffset         int     `json:"day_offset"`
	IsDefaultSelected bool    `json:"is_default_selected"`
}

func RatePlanActivities(ctx context.Context, propertyID, planID int64) ([]models.RatePlanActivity, error) {
	return model.Query[models.RatePlanActivity]().
		WhereEq("property_id", propertyID).
		WhereEq("rate_plan_id", planID).
		WhereEq("active", true).
		With("charge_item").
		OrderBy("position").
		OrderBy("id").
		Get(ctx)
}

func SaveRatePlanActivities(ctx context.Context, prop *models.Property, actor *models.User, planID int64, items []PackageActivityInput) ([]models.RatePlanActivity, error) {
	if err := validateActivityInputs(items); err != nil {
		return nil, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.RatePlanActivity, error) {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return nil, err
		}
		if plan.IsArchived() || !plan.IsPackage() {
			return nil, ErrPackageActivityNotPackage
		}
		changed, err := syncRatePlanActivitiesTx(ctx, prop.ID, plan.ID, items)
		if err != nil {
			return nil, err
		}
		if changed {
			if err := core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.activities_updated", "rate_plan", plan.ID, nil); err != nil {
				return nil, err
			}
		}
		return RatePlanActivities(ctx, prop.ID, plan.ID)
	})
}

func validateActivityInputs(items []PackageActivityInput) error {
	for _, item := range items {
		if item.ChargeItemID < 1 || strings.TrimSpace(item.Name) == "" || len(strings.TrimSpace(item.Name)) > 120 {
			return ErrPackageActivityInvalid
		}
		if item.DayOffset < 0 || item.DayOffset > 60 {
			return ErrPackageActivityInvalid
		}
		start := core.TrimOptional(item.StartsAt)
		end := core.TrimOptional(item.EndsAt)
		if (start == nil) != (end == nil) {
			return ErrPackageActivityInvalid
		}
		if start != nil && (!activityClockPattern.MatchString(*start) || !activityClockPattern.MatchString(*end) || *end <= *start) {
			return ErrPackageActivityInvalid
		}
	}
	return nil
}

func syncRatePlanActivitiesTx(ctx context.Context, propertyID, planID int64, items []PackageActivityInput) (bool, error) {
	existing, err := model.Query[models.RatePlanActivity]().WhereEq("property_id", propertyID).WhereEq("rate_plan_id", planID).WhereEq("active", true).Get(ctx)
	if err != nil {
		return false, err
	}
	byID := make(map[int64]models.RatePlanActivity, len(existing))
	for _, row := range existing {
		byID[row.ID] = row
	}
	chargeItems, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).Get(ctx)
	if err != nil {
		return false, err
	}
	ciMap := make(map[int64]models.ChargeItem, len(chargeItems))
	for _, c := range chargeItems {
		ciMap[c.ID] = c
	}
	kept := make(map[int64]bool, len(items))
	changed := false
	for pos, input := range items {
		var row *models.RatePlanActivity
		if input.ID != nil {
			found, ok := byID[*input.ID]
			if !ok || kept[found.ID] {
				return false, ErrPackageActivityStale
			}
			row = &found
			kept[found.ID] = true
		}
		ci, ok := ciMap[input.ChargeItemID]
		if !ok || (!ci.Active && (row == nil || row.ChargeItemID != ci.ID)) {
			return false, ErrPackageActivityStale
		}
		rowChanged, err := upsertActivityRow(ctx, propertyID, planID, pos, row, input)
		if err != nil {
			return false, err
		}
		changed = changed || rowChanged
	}
	for _, row := range existing {
		if !kept[row.ID] {
			if _, err := db.Exec(ctx, "update rate_plan_activities set active = false, updated_at = now() where property_id = ? and rate_plan_id = ? and id = ?", propertyID, planID, row.ID); err != nil {
				return false, err
			}
			changed = true
		}
	}
	return changed, nil
}

func upsertActivityRow(ctx context.Context, propertyID, planID int64, pos int, existing *models.RatePlanActivity, input PackageActivityInput) (bool, error) {
	name := strings.TrimSpace(input.Name)
	start, end := core.TrimOptional(input.StartsAt), core.TrimOptional(input.EndsAt)
	if existing == nil {
		rec := models.RatePlanActivity{
			PropertyID: propertyID, RatePlanID: planID, ChargeItemID: input.ChargeItemID,
			Name: name, StartsAt: start, EndsAt: end, DayOffset: input.DayOffset,
			Active: true, IsDefaultSelected: input.IsDefaultSelected, Position: pos,
		}
		return true, model.Create(ctx, &rec)
	}
	if existing.ChargeItemID == input.ChargeItemID && existing.Name == name &&
		equalStringPtr(existing.StartsAt, start) && equalStringPtr(existing.EndsAt, end) &&
		existing.DayOffset == input.DayOffset && existing.IsDefaultSelected == input.IsDefaultSelected &&
		existing.Position == pos {
		return false, nil
	}
	existing.ChargeItemID, existing.Name = input.ChargeItemID, name
	existing.StartsAt, existing.EndsAt = start, end
	existing.DayOffset, existing.IsDefaultSelected, existing.Position = input.DayOffset, input.IsDefaultSelected, pos
	return true, model.Save(ctx, existing)
}

func equalStringPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
