package booking

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var ErrBookingPolicyAmount = errors.New("Enter a valid fee with at most two decimal places.")

var ErrBookingPolicy = errors.New("Choose a valid fee type and enter up to 20 steps with different thresholds from 0 to 365 days.")

type BookingPolicy struct {
	models.BookingCancellationPolicy
	Steps []models.BookingCancellationStep `json:"steps"`
}

func CurrentBookingPolicy(ctx context.Context, propertyID int64) (*BookingPolicy, error) {
	return loadBookingPolicy(ctx, propertyID, nil)
}

func loadBookingPolicy(ctx context.Context, propertyID int64, id *int64) (*BookingPolicy, error) {
	query := model.Query[models.BookingCancellationPolicy]().WhereEq("property_id", propertyID)
	if id == nil {
		query = query.WhereEq("active", true)
	} else {
		query = query.WhereEq("id", *id)
	}
	policy, err := query.First(ctx)
	if id == nil && db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	steps, err := model.Query[models.BookingCancellationStep]().WhereEq("policy_id", policy.ID).OrderByDesc("days_before").Get(ctx)
	return &BookingPolicy{BookingCancellationPolicy: policy, Steps: steps}, err
}

func SaveBookingPolicy(ctx context.Context, prop *models.Property, actor *models.User, policy BookingPolicy) error {
	if err := validateBookingPolicy(policy); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", prop.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update booking_cancellation_policies set active = false where property_id = ? and active", prop.ID); err != nil {
			return err
		}
		row := models.BookingCancellationPolicy{PropertyID: prop.ID, Mode: policy.Mode, Basis: policy.Basis, Active: true}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		for _, step := range policy.Steps {
			step = models.BookingCancellationStep{PolicyID: row.ID, DaysBefore: step.DaysBefore, Value: step.Value}
			if err := model.Create(ctx, &step); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, &prop.ID, actor, "booking-website.cancellation-policy-updated", "booking_cancellation_policy", row.ID,
			map[string]any{"mode": policy.Mode, "basis": policy.Basis, "steps": policy.Steps})
	})
}

func validateBookingPolicy(policy BookingPolicy) error {
	if !slices.ContainsFunc(models.BookingCancellationModes(), func(o models.EnumOption) bool { return o.Value == string(policy.Mode) }) ||
		!slices.ContainsFunc(models.BookingCancellationBases(), func(o models.EnumOption) bool { return o.Value == string(policy.Basis) }) {
		return ErrBookingPolicy
	}
	if policy.Mode == models.BookingCancellationFree {
		if len(policy.Steps) != 0 {
			return ErrBookingPolicy
		}
		return nil
	}
	if len(policy.Steps) == 0 || len(policy.Steps) > 20 {
		return ErrBookingPolicy
	}
	maximum := numeric.MustParse("9999999999.99")
	if policy.Mode == models.BookingCancellationPercent {
		maximum = numeric.FromInt(100)
	}
	days := make(map[int]bool)
	for _, step := range policy.Steps {
		if step.DaysBefore < 0 || step.DaysBefore > 365 || days[step.DaysBefore] {
			return ErrBookingPolicy
		}
		if step.Value.Sign() < 0 || step.Value.Cmp(maximum) > 0 || !step.Value.Equal(step.Value.Round(2)) {
			return ErrBookingPolicyAmount
		}
		days[step.DaysBefore] = true
	}
	return nil
}

func bookingPolicyFee(policy *BookingPolicy, hold models.BookingHold, quote inventory.StayQuote, notice int) (numeric.Decimal, error) {
	if policy == nil {
		if notice >= hold.CancellationDays {
			return numeric.FromInt(0), nil
		}
		return quote.Total.Mul(hold.CancellationPercent).Div(numeric.FromInt(100), 2), nil
	}
	if policy.Mode == models.BookingCancellationFree {
		return numeric.FromInt(0), nil
	}
	if len(policy.Steps) == 0 {
		return numeric.Decimal{}, fmt.Errorf("cancellation policy %d has no fee steps", policy.ID)
	}
	step := policy.Steps[len(policy.Steps)-1]
	for _, candidate := range policy.Steps {
		if notice >= candidate.DaysBefore {
			step = candidate
			break
		}
	}
	if policy.Mode == models.BookingCancellationFixed {
		return step.Value.Round(2), nil
	}
	base := quote.Total
	if policy.Basis == models.BookingCancellationFirstNight && len(quote.Nights) != 0 {
		base = quote.Nights[0].Amount
	}
	return base.Mul(step.Value).Div(numeric.FromInt(100), 2), nil
}
