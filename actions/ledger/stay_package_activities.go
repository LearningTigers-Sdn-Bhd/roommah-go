package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrActivityNotInPackage = errors.New("activity_not_in_package")
	ErrActivityDateInvalid  = errors.New("activity_date_outside_stay")
)

type StayPackageActivityInput struct {
	RatePlanActivityID int64     `json:"rate_plan_activity_id"`
	ActivityDate       date.Date `json:"activity_date"`
	StartsAt           *string   `json:"starts_at"`
	EndsAt             *string   `json:"ends_at"`
	Quantity           int       `json:"quantity"`
}

func StayPackageActivities(ctx context.Context, propertyID, stayID int64) ([]models.StayPackageActivity, error) {
	return model.Query[models.StayPackageActivity]().
		WhereEq("property_id", propertyID).
		WhereEq("stay_id", stayID).
		OrderBy("activity_date").
		OrderBy("starts_at").
		OrderBy("id").
		Get(ctx)
}

func saveStayPackageActivitiesTx(ctx context.Context, prop *models.Property, stay models.Stay, plan models.RatePlan, picks []StayPackageActivityInput) error {
	if len(picks) == 0 {
		return nil
	}
	if stay.IsDayUse() || stay.ArrivalDate.Before(prop.BusinessDate) || !plan.IsPackage() || plan.IsDayPackage() {
		return ErrActivityNotInPackage
	}
	suggestions, err := inventory.RatePlanActivities(ctx, prop.ID, plan.ID)
	if err != nil {
		return err
	}
	byID := make(map[int64]models.RatePlanActivity, len(suggestions))
	for _, s := range suggestions {
		byID[s.ID] = s
	}
	seen := make(map[int64]bool, len(picks))
	for _, pick := range picks {
		sugg, ok := byID[pick.RatePlanActivityID]
		if !ok || sugg.ChargeItem == nil || !sugg.ChargeItem.Active || seen[sugg.ID] {
			return ErrActivityNotInPackage
		}
		seen[sugg.ID] = true
		if pick.ActivityDate.IsZero() || pick.ActivityDate.Before(stay.ArrivalDate) || pick.ActivityDate.After(stay.DepartureDate) {
			return ErrActivityDateInvalid
		}
		qty := pick.Quantity
		if qty < 1 {
			qty = max(1, stay.Adults+stay.Children)
		}
		start, end := sugg.StartsAt, sugg.EndsAt
		if core.TrimOptional(pick.StartsAt) != nil && core.TrimOptional(pick.EndsAt) != nil {
			start, end = core.TrimOptional(pick.StartsAt), core.TrimOptional(pick.EndsAt)
		}
		row := models.StayPackageActivity{
			PropertyID:         prop.ID,
			StayID:             stay.ID,
			RatePlanActivityID: new(sugg.ID),
			ChargeItemID:       sugg.ChargeItemID,
			Name:               strings.TrimSpace(sugg.Name),
			ActivityDate:       pick.ActivityDate,
			StartsAt:           start,
			EndsAt:             end,
			Quantity:           qty,
			IncludedInPackage:  true,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}
