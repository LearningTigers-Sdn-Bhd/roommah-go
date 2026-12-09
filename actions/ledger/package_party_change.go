package ledger

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var ErrPackageNightsCharged = errors.New("package_nights_charged")

func ChangeStayParty(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, adults int, childAges []int) (models.Stay, error) {
	if adults < 1 {
		return models.Stay{}, inventory.ErrStayAdultsInvalid
	}
	if len(childAges) > 50 {
		return models.Stay{}, inventory.ErrChildAgesInvalid
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return models.Stay{}, err
		}
		if stay.IsDayUse() || (stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn) {
			return models.Stay{}, ErrStayTransitionInvalid
		}
		ut, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", stay.UnitTypeID).First(ctx)
		if err != nil {
			return models.Stay{}, err
		}
		if adults > ut.MaxAdults {
			return models.Stay{}, inventory.ErrAdultsExceedUnitMax
		}
		plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", stay.RatePlanID).First(ctx)
		if err != nil {
			return models.Stay{}, err
		}
		nights, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
		if err != nil {
			return models.Stay{}, err
		}
		if plan.IsPackage() && !plan.IsDayPackage() {
			if err := repricePackagePartyTx(ctx, stay, plan, ut, nights, adults, childAges); err != nil {
				return models.Stay{}, err
			}
		} else if !stay.IsFree() {
			if err := repriceNonPackageNightsTx(ctx, stay, plan, ut, nights, adults, childAges); err != nil {
				return models.Stay{}, err
			}
		}
		stay.Adults, stay.Children = adults, len(childAges)
		if err := model.Save(ctx, &stay); err != nil {
			return models.Stay{}, err
		}
		if _, err := db.Exec(ctx, "delete from stay_child_ages where stay_id = ?", stay.ID); err != nil {
			return stay, err
		}
		if err := writeStayChildAges(ctx, stay.ID, childAges); err != nil {
			return models.Stay{}, err
		}
		if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated); err != nil {
			return stay, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.party_changed", "stay", stay.ID, map[string]any{
			"adults": adults, "children": len(childAges),
		})
		return stay, err
	})
}

func repricePackagePartyTx(ctx context.Context, stay models.Stay, plan models.RatePlan, ut models.UnitType, nights []models.StayNight, newAdults int, newAges []int) error {
	var pkgNights, extraNights []models.StayNight
	for _, n := range nights {
		if n.RatePlanID == stay.RatePlanID {
			pkgNights = append(pkgNights, n)
		} else {
			extraNights = append(extraNights, n)
		}
	}
	if len(pkgNights) > 0 {
		if err := applyPackagePartyDiffTx(ctx, stay, plan, pkgNights, newAdults, newAges); err != nil {
			return err
		}
	}
	return repriceExtraNightsForPartyTx(ctx, stay, ut, extraNights, newAdults, newAges)
}

func applyPackagePartyDiffTx(ctx context.Context, stay models.Stay, plan models.RatePlan, pkgNights []models.StayNight, newAdults int, newAges []int) error {
	bookingStays, err := siblingPackageStays(ctx, stay)
	if err != nil {
		return err
	}
	start, err := packageStartDate(ctx, stay)
	if err != nil {
		return err
	}
	beforeLines, afterLines, err := buildPartyQuoteLines(ctx, bookingStays, stay.ID, newAdults, newAges)
	if err != nil {
		return err
	}
	beforeQ, err := inventory.QuotePackageLines(ctx, plan, start, beforeLines)
	if err != nil {
		return err
	}
	afterQ, err := inventory.QuotePackageLines(ctx, plan, start, afterLines)
	if err != nil {
		return err
	}
	diff := afterQ.Total.Sub(beforeQ.Total).Round(2)
	if diff.IsZero() || (diff.Sign() < 0 && (plan.DropOutPricing == nil || *plan.DropOutPricing != models.PackageDropOutReprice)) {
		return nil
	}
	open, err := unchargedStayNights(ctx, pkgNights)
	if err != nil {
		return err
	}
	if len(open) == 0 {
		return ErrPackageNightsCharged
	}
	openTotal := sumStayNights(open).Add(diff).Round(2)
	if openTotal.Sign() < 0 {
		openTotal = numeric.MustParse("0.00")
	}
	weights := make([]numeric.Decimal, len(open))
	for i, n := range open {
		weights[i] = n.Amount
	}
	shares := core.AllocateDecimalByWeights(openTotal, weights)
	for i, n := range open {
		if _, err := db.Exec(ctx, "update stay_nights set amount = ?, override_amount = ? where id = ?", shares[i], shares[i], n.ID); err != nil {
			return err
		}
	}
	return nil
}

func siblingPackageStays(ctx context.Context, stay models.Stay) ([]models.Stay, error) {
	if stay.StayGroupID == nil {
		return []models.Stay{stay}, nil
	}
	return db.Select[models.Stay](ctx, `
		select * from stays
		where property_id = ? and stay_group_id = ? and rate_plan_id = ?
			and status in ('confirmed', 'checked_in')
		order by id asc
	`, stay.PropertyID, *stay.StayGroupID, stay.RatePlanID)
}

func packageStartDate(ctx context.Context, stay models.Stay) (date.Date, error) {
	link, err := model.Query[models.PackageStay]().WhereEq("stay_id", stay.ID).First(ctx)
	if db.IsNotFound(err) {
		return stay.ArrivalDate, nil
	}
	if err != nil {
		return date.Date{}, err
	}
	earliest := stay.ArrivalDate
	stayMin, err := db.SelectOne[*date.Date](ctx, `
		select min(s.arrival_date) from package_stays ps join stays s on s.id = ps.stay_id
		where ps.package_group_id = ?
	`, link.PackageGroupID)
	if err != nil {
		return date.Date{}, err
	}
	if stayMin != nil && stayMin.Before(earliest) {
		earliest = *stayMin
	}
	extMin, err := db.SelectOne[*date.Date](ctx, `
		select min(arrival_date) from package_external_legs where selling_stay_id = ?
	`, link.SellingStayID)
	if err != nil {
		return date.Date{}, err
	}
	if extMin != nil && extMin.Before(earliest) {
		earliest = *extMin
	}
	return earliest, nil
}

func buildPartyQuoteLines(ctx context.Context, stays []models.Stay, changedID int64, newAdults int, newAges []int) ([]inventory.PackageLineInput, []inventory.PackageLineInput, error) {
	before := make([]inventory.PackageLineInput, 0, len(stays))
	after := make([]inventory.PackageLineInput, 0, len(stays))
	for _, s := range stays {
		ages, err := StayChildAges(ctx, s.PropertyID, s.ID)
		if err != nil {
			return nil, nil, err
		}
		before = append(before, inventory.PackageLineInput{UnitTypeID: s.UnitTypeID, Adults: s.Adults, ChildAges: ages})
		if s.ID == changedID {
			after = append(after, inventory.PackageLineInput{UnitTypeID: s.UnitTypeID, Adults: newAdults, ChildAges: newAges})
		} else {
			after = append(after, inventory.PackageLineInput{UnitTypeID: s.UnitTypeID, Adults: s.Adults, ChildAges: ages})
		}
	}
	return before, after, nil
}

func unchargedStayNights(ctx context.Context, nights []models.StayNight) ([]models.StayNight, error) {
	var open []models.StayNight
	for _, n := range nights {
		posted, err := IsNightPosted(ctx, n.ID)
		if err != nil {
			return nil, err
		}
		if !posted {
			open = append(open, n)
		}
	}
	return open, nil
}

func repriceExtraNightsForPartyTx(ctx context.Context, stay models.Stay, ut models.UnitType, extraNights []models.StayNight, adults int, ages []int) error {
	open, err := unchargedStayNights(ctx, extraNights)
	if err != nil || len(open) == 0 {
		return err
	}
	for _, n := range open {
		extraPlan, err := model.Query[models.RatePlan]().WhereEq("property_id", stay.PropertyID).WhereEq("id", n.RatePlanID).First(ctx)
		if err != nil {
			return err
		}
		q, err := inventory.QuoteStay(ctx, extraPlan, ut, n.Date, n.Date.AddDays(1), adults, len(ages), ages...)
		if err != nil {
			return err
		}
		qn := q.Nights[0]
		if _, err := db.Exec(ctx, `
			update stay_nights set base_amount = ?, extra_amount = ?, supplement_amount = ?, discount_amount = ?, amount = ? where id = ?
		`, qn.BaseAmount, qn.ExtraAmount, qn.SupplementAmount, qn.DiscountAmount, qn.Amount, n.ID); err != nil {
			return err
		}
	}
	return nil
}

func repriceNonPackageNightsTx(ctx context.Context, stay models.Stay, plan models.RatePlan, ut models.UnitType, nights []models.StayNight, adults int, ages []int) error {
	if plan.IsComplimentary {
		return nil
	}
	open, err := unchargedStayNights(ctx, nights)
	if err != nil || len(open) == 0 {
		return err
	}
	for _, n := range open {
		if n.OverrideAmount != nil {
			continue
		}
		q, err := inventory.QuoteStay(ctx, plan, ut, n.Date, n.Date.AddDays(1), adults, len(ages), ages...)
		if err != nil {
			return err
		}
		qn := q.Nights[0]
		if _, err := db.Exec(ctx, `
			update stay_nights set base_amount = ?, extra_amount = ?, supplement_amount = ?, discount_amount = ?, amount = ? where id = ?
		`, qn.BaseAmount, qn.ExtraAmount, qn.SupplementAmount, qn.DiscountAmount, qn.Amount, n.ID); err != nil {
			return err
		}
	}
	return nil
}
