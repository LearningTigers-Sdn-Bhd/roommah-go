package inventory

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrParentDiscountsUnavailable = errors.New("parent discounts can be copied only to a derived plan with no discounts")

func CopyParentStayDiscounts(ctx context.Context, prop *models.Property, actor *models.User, planID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return err
		}
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return err
		}
		if plan.IsArchived() || plan.ParentRatePlanID == nil {
			return ErrParentDiscountsUnavailable
		}
		available, err := parentDiscountsAvailable(ctx, plan.ID, *plan.ParentRatePlanID)
		if err != nil {
			return err
		}
		if !available {
			return ErrParentDiscountsUnavailable
		}
		rules, err := model.Query[models.RatePlanStayDiscount]().WhereEq("rate_plan_id", *plan.ParentRatePlanID).Get(ctx)
		if err != nil {
			return err
		}
		rows := make([]StayDiscountInput, 0, len(rules))
		for _, rule := range rules {
			rows = append(rows, StayDiscountInput{MinNights: rule.MinNights, DiscountType: rule.DiscountType, Value: rule.Value, FromNight: rule.FromNight})
		}
		_, err = SaveStayDiscounts(ctx, prop, actor, planID, rows)
		return err
	})
}
