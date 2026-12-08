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

var ErrPackageExtraPlanMissing = errors.New("package_extra_plan_missing")

type PackageDateNight struct {
	Date             date.Date
	RatePlanID       int64
	BaseAmount       numeric.Decimal
	ExtraAmount      numeric.Decimal
	SupplementAmount numeric.Decimal
	DiscountAmount   numeric.Decimal
	OverrideAmount   *numeric.Decimal
	OverrideReason   *string
	Amount           numeric.Decimal
}

type PackageDatesPlan struct {
	Kept   []models.StayNight
	Nights []PackageDateNight
}

func PlanPackageStayDates(
	ctx context.Context,
	stay models.Stay,
	plan models.RatePlan,
	targetType models.UnitType,
	existing []models.StayNight,
	newArrival, newDeparture date.Date,
) (PackageDatesPlan, error) {
	dates := stayDateRange(newArrival, newDeparture)
	if stay.Status == models.StayCheckedIn {
		return planCheckedInPackageDates(ctx, stay, plan, targetType, existing, dates)
	}
	return planConfirmedPackageDates(ctx, stay, plan, targetType, existing, dates)
}

func planConfirmedPackageDates(
	ctx context.Context,
	stay models.Stay,
	plan models.RatePlan,
	targetType models.UnitType,
	existing []models.StayNight,
	dates []date.Date,
) (PackageDatesPlan, error) {
	var pkgNights []models.StayNight
	for _, n := range existing {
		if n.RatePlanID == stay.RatePlanID {
			pkgNights = append(pkgNights, n)
		}
	}
	count := min(len(pkgNights), len(dates))
	var rescaled []numeric.Decimal
	if count > 0 && count < len(pkgNights) {
		total := sumStayNights(pkgNights)
		weights := make([]numeric.Decimal, count)
		for i := range count {
			weights[i] = pkgNights[i].Amount
		}
		rescaled = core.AllocateDecimalByWeights(total, weights)
	}
	planned := make([]PackageDateNight, 0, len(dates))
	for i := range count {
		src := pkgNights[i]
		amt, ov := src.Amount, src.OverrideAmount
		if rescaled != nil {
			amt = rescaled[i]
			ov = new(rescaled[i])
		}
		planned = append(planned, PackageDateNight{
			Date: dates[i], RatePlanID: src.RatePlanID,
			BaseAmount: src.BaseAmount, ExtraAmount: src.ExtraAmount,
			SupplementAmount: src.SupplementAmount, DiscountAmount: src.DiscountAmount,
			OverrideAmount: ov, OverrideReason: src.OverrideReason, Amount: amt,
		})
	}
	extraDates := dates[count:]
	if len(extraDates) == 0 {
		return PackageDatesPlan{Nights: planned}, nil
	}
	extras, err := quotePackageExtraDates(ctx, stay, plan, targetType, extraDates)
	if err != nil {
		return PackageDatesPlan{}, err
	}
	return PackageDatesPlan{Nights: append(planned, extras...)}, nil
}

func planCheckedInPackageDates(
	ctx context.Context,
	stay models.Stay,
	plan models.RatePlan,
	targetType models.UnitType,
	existing []models.StayNight,
	dates []date.Date,
) (PackageDatesPlan, error) {
	held := make(map[date.Date]models.StayNight, len(existing))
	for _, n := range existing {
		held[n.Date] = n
	}
	var kept []models.StayNight
	var extraDates []date.Date
	for _, d := range dates {
		if n, ok := held[d]; ok {
			kept = append(kept, n)
		} else {
			extraDates = append(extraDates, d)
		}
	}
	if len(extraDates) == 0 {
		return PackageDatesPlan{Kept: kept}, nil
	}
	extras, err := quotePackageExtraDates(ctx, stay, plan, targetType, extraDates)
	if err != nil {
		return PackageDatesPlan{}, err
	}
	return PackageDatesPlan{Kept: kept, Nights: extras}, nil
}

func quotePackageExtraDates(ctx context.Context, stay models.Stay, plan models.RatePlan, targetType models.UnitType, dates []date.Date) ([]PackageDateNight, error) {
	if plan.ExtraNightRatePlanID == nil {
		return nil, ErrPackageExtraPlanMissing
	}
	extraPlan, err := model.Query[models.RatePlan]().
		WhereEq("property_id", stay.PropertyID).
		WhereEq("id", *plan.ExtraNightRatePlanID).
		WhereEq("active", true).
		WhereNull("archived_at").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrPackageExtraPlanMissing
	}
	if err != nil {
		return nil, err
	}
	ages, err := StayChildAges(ctx, stay.PropertyID, stay.ID)
	if err != nil {
		return nil, err
	}
	out := make([]PackageDateNight, 0, len(dates))
	for _, run := range consecutiveDateRuns(dates) {
		quote, err := inventory.QuoteStay(ctx, extraPlan, targetType, run[0], run[len(run)-1].AddDays(1), stay.Adults, stay.Children, ages...)
		if err != nil {
			return nil, err
		}
		for _, qn := range quote.Nights {
			out = append(out, PackageDateNight{
				Date: qn.Date, RatePlanID: extraPlan.ID,
				BaseAmount: qn.BaseAmount, ExtraAmount: qn.ExtraAmount,
				SupplementAmount: qn.SupplementAmount, DiscountAmount: qn.DiscountAmount,
				Amount: qn.Amount,
			})
		}
	}
	return out, nil
}

func stayDateRange(arrival, departure date.Date) []date.Date {
	var dates []date.Date
	for d := arrival; d.Before(departure); d = d.AddDays(1) {
		dates = append(dates, d)
	}
	return dates
}

func consecutiveDateRuns(dates []date.Date) [][]date.Date {
	var runs [][]date.Date
	for _, d := range dates {
		if n := len(runs); n > 0 {
			last := runs[n-1]
			if last[len(last)-1].AddDays(1) == d {
				runs[n-1] = append(last, d)
				continue
			}
		}
		runs = append(runs, []date.Date{d})
	}
	return runs
}
