package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrOwnershipSharesRequired     = errors.New("add at least one owner share for this unit")
	ErrOwnershipSharesMustTotal100 = errors.New("ownership shares for a unit must total exactly 100.00%")
	ErrOwnershipShareInvalid       = errors.New("each ownership share must be greater than 0.00% and at most 100.00%")
	ErrOwnershipDuplicateOwner     = errors.New("each unit owner can appear only once in an ownership period")
	ErrOwnershipDatesInvalid       = errors.New("end date cannot be before start date")
	ErrOwnershipDatesOverlap       = errors.New("these dates overlap another ownership period for this unit")
	ErrOwnershipAlreadyEnded       = errors.New("this ownership period already has an end date")
	ErrOwnershipUnitArchived       = errors.New("cannot assign ownership on an archived unit")
	ErrOwnershipLockedByStatement  = errors.New("a statement already uses this period; end the period and start a new one instead")
)

type OwnershipShareInput struct {
	UnitOwnerID  int64           `json:"unit_owner_id"`
	SharePercent numeric.Decimal `json:"share_percent"`
}

type OwnershipPeriodInput struct {
	UnitID               int64
	StartsOn             date.Date
	EndsOn               *date.Date
	ManagementFeePercent numeric.Decimal
	Shares               []OwnershipShareInput
}

// periodLockedByStatementHook is wired in owner_statements.go once owner_statements exists.
var periodLockedByStatementHook func(ctx context.Context, propID int64, period models.UnitOwnershipPeriod) (bool, error)

func ValidateOwnershipShares(shares []OwnershipShareInput) error {
	if len(shares) == 0 {
		return ErrOwnershipSharesRequired
	}
	seen := make(map[int64]bool, len(shares))
	total := numeric.MustParse("0.00")
	hundred := numeric.MustParse("100.00")

	for _, s := range shares {
		if s.UnitOwnerID <= 0 {
			return ErrOwnershipShareInvalid
		}
		if seen[s.UnitOwnerID] {
			return ErrOwnershipDuplicateOwner
		}
		seen[s.UnitOwnerID] = true
		if s.SharePercent.Sign() <= 0 || s.SharePercent.Cmp(hundred) > 0 || !s.SharePercent.Equal(s.SharePercent.Round(2)) {
			return ErrOwnershipShareInvalid
		}
		total = total.Add(s.SharePercent.Round(2)).Round(2)
	}
	if !total.Equal(hundred) {
		return ErrOwnershipSharesMustTotal100
	}
	return nil
}

func CreateUnitOwnershipPeriod(ctx context.Context, prop *models.Property, actor *models.User, input OwnershipPeriodInput) (models.UnitOwnershipPeriod, error) {
	if err := ValidateOwnershipShares(input.Shares); err != nil {
		return models.UnitOwnershipPeriod{}, err
	}
	if !isValidPercent(input.ManagementFeePercent) {
		return models.UnitOwnershipPeriod{}, ErrPercentOutOfRange
	}
	if input.EndsOn != nil && input.EndsOn.Before(input.StartsOn) {
		return models.UnitOwnershipPeriod{}, ErrOwnershipDatesInvalid
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitOwnershipPeriod, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", input.UnitID, prop.ID)
		if err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		if unit.IsArchived() {
			return models.UnitOwnershipPeriod{}, ErrOwnershipUnitArchived
		}
		if err := verifyOwnersActiveInProperty(ctx, prop.ID, input.Shares); err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		if overlaps, err := hasOverlappingPeriodTx(ctx, unit.ID, 0, input.StartsOn, input.EndsOn); err != nil {
			return models.UnitOwnershipPeriod{}, err
		} else if overlaps {
			return models.UnitOwnershipPeriod{}, ErrOwnershipDatesOverlap
		}

		period := models.UnitOwnershipPeriod{
			PropertyID:           prop.ID,
			UnitID:               unit.ID,
			StartsOn:             input.StartsOn,
			EndsOn:               input.EndsOn,
			ManagementFeePercent: input.ManagementFeePercent.Round(2),
		}
		if err := model.Create(ctx, &period); err != nil {
			if isExclusionViolation(err) {
				return models.UnitOwnershipPeriod{}, ErrOwnershipDatesOverlap
			}
			return models.UnitOwnershipPeriod{}, err
		}

		shares, err := insertOwnershipSharesTx(ctx, prop.ID, period.ID, unit.ID, input.Shares)
		if err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		period.Shares = shares

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_ownership.created", "unit_ownership_period", period.ID, map[string]any{
			"unit_id": unit.ID, "starts_on": period.StartsOn.String(), "management_fee_percent": period.ManagementFeePercent.String(), "owners_count": len(shares),
		})
		return period, err
	})
}

func UpdateUnitOwnershipPeriod(ctx context.Context, prop *models.Property, actor *models.User, periodID int64, feePct numeric.Decimal, shares []OwnershipShareInput) (models.UnitOwnershipPeriod, error) {
	if err := ValidateOwnershipShares(shares); err != nil {
		return models.UnitOwnershipPeriod{}, err
	}
	if !isValidPercent(feePct) {
		return models.UnitOwnershipPeriod{}, ErrPercentOutOfRange
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitOwnershipPeriod, error) {
		period, err := db.SelectOne[models.UnitOwnershipPeriod](ctx, "select * from unit_ownership_periods where id = ? and property_id = ? for update", periodID, prop.ID)
		if err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		if periodLockedByStatementHook != nil {
			locked, err := periodLockedByStatementHook(ctx, prop.ID, period)
			if err != nil {
				return models.UnitOwnershipPeriod{}, err
			}
			if locked {
				return models.UnitOwnershipPeriod{}, ErrOwnershipLockedByStatement
			}
		}
		if err := verifyOwnersActiveInProperty(ctx, prop.ID, shares); err != nil {
			return models.UnitOwnershipPeriod{}, err
		}

		period.ManagementFeePercent = feePct.Round(2)
		if err := model.Save(ctx, &period); err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		if _, err := db.Exec(ctx, "delete from unit_ownership_shares where period_id = ? and property_id = ?", period.ID, prop.ID); err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		savedShares, err := insertOwnershipSharesTx(ctx, prop.ID, period.ID, period.UnitID, shares)
		if err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		period.Shares = savedShares

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_ownership.updated", "unit_ownership_period", period.ID, map[string]any{
			"unit_id": period.UnitID, "management_fee_percent": period.ManagementFeePercent.String(), "owners_count": len(savedShares),
		})
		return period, err
	})
}

func EndUnitOwnershipPeriod(ctx context.Context, prop *models.Property, actor *models.User, periodID int64, endsOn date.Date) (models.UnitOwnershipPeriod, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitOwnershipPeriod, error) {
		period, err := db.SelectOne[models.UnitOwnershipPeriod](ctx, "select * from unit_ownership_periods where id = ? and property_id = ? for update", periodID, prop.ID)
		if err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		if period.EndsOn != nil {
			return models.UnitOwnershipPeriod{}, ErrOwnershipAlreadyEnded
		}
		if endsOn.Before(period.StartsOn) {
			return models.UnitOwnershipPeriod{}, ErrOwnershipDatesInvalid
		}
		period.EndsOn = &endsOn
		if err := model.Save(ctx, &period); err != nil {
			return models.UnitOwnershipPeriod{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_ownership.ended", "unit_ownership_period", period.ID, map[string]any{
			"unit_id": period.UnitID, "ends_on": endsOn.String(),
		})
		return period, err
	})
}

func verifyOwnersActiveInProperty(ctx context.Context, propertyID int64, shares []OwnershipShareInput) error {
	for _, s := range shares {
		owner, err := model.Query[models.UnitOwner]().
			WhereEq("id", s.UnitOwnerID).WhereEq("property_id", propertyID).First(ctx)
		if err != nil {
			return err
		}
		if owner.IsArchived() {
			return ErrUnitOwnerArchived
		}
	}
	return nil
}

func hasOverlappingPeriodTx(ctx context.Context, unitID, ignorePeriodID int64, startsOn date.Date, endsOn *date.Date) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_ownership_periods
			where unit_id = ? and id <> ?
			  and daterange(starts_on, ends_on, '[]') && daterange(?::date, ?::date, '[]')
		)
	`, unitID, ignorePeriodID, startsOn, endsOn)
}

func insertOwnershipSharesTx(ctx context.Context, propertyID, periodID, unitID int64, shares []OwnershipShareInput) ([]models.UnitOwnershipShare, error) {
	out := make([]models.UnitOwnershipShare, 0, len(shares))
	for _, s := range shares {
		row := models.UnitOwnershipShare{
			PropertyID:   propertyID,
			PeriodID:     periodID,
			UnitID:       unitID,
			UnitOwnerID:  s.UnitOwnerID,
			SharePercent: s.SharePercent.Round(2),
		}
		if err := model.Create(ctx, &row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func isExclusionViolation(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "23P01") || strings.Contains(err.Error(), "unit_ownership_periods_no_overlap"))
}
