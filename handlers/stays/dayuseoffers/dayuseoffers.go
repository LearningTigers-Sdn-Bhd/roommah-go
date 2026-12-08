package dayuseoffers

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type Query struct {
	OverrideStopSell bool      `json:"override_stop_sell"`
	WalkIn           bool      `json:"walk_in"`
	EndTime          string    `json:"end_time"`
	UnitTypeID       int64     `json:"unit_type_id"`
	RatePlanID       int64     `json:"rate_plan_id"`
	Date             date.Date `json:"date"`
	StartTime        string    `json:"start_time"`
	Hours            int       `json:"hours"`
	Adults           int       `json:"adults"`
	ChildAges        []int     `json:"child_ages"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Date.Before(prop.BusinessDate) {
		return web.Invalid("arrival_date", ledger.ErrDayUseDate.Error())
	}
	late := false
	if q.WalkIn && q.Date == prop.BusinessDate {
		now := date.Now(r).In(core.PropertyLocation(r, prop.ID))
		if core.PropertyToday(r, prop.ID) != prop.BusinessDate {
			return web.JSON(map[string]any{"error": ledger.ErrDayUseAuditPending.Error()})
		}
		requested, err := inventory.ParseLocalClock(q.StartTime)
		late = err == nil && requested < now.Hour()*60+now.Minute()
	}
	start, _, err := ledger.DayUseBookingSlot(q.StartTime, 1, "", late)
	if err != nil {
		return web.Invalid("start_time", err.Error())
	}
	plan, err := ledger.FindActiveRatePlan(r, prop.ID, q.UnitTypeID, q.RatePlanID)
	if db.IsNotFound(err) || errors.Is(err, inventory.ErrRatePlanMismatch) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := inventory.CheckDayUseUnitType(r, prop.ID, q.UnitTypeID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrDayUseBedType) {
			return web.Invalid("unit_type_id", err.Error())
		}
		return web.Fail(err)
	}
	offers := []inventory.DayUseOffer{}
	var dayPackageQuote *inventory.PackageBreakdown
	if plan.PricingBasis == models.PricingDayUse {
		offers, err = inventory.DayUseOffers(r, plan, q.UnitTypeID, q.Date, start, late, q.OverrideStopSell && guards.HasPermission(r, models.PermRatesOverride))
		if errors.Is(err, inventory.ErrRestrictionBlocked) {
			return web.JSON(map[string]any{"error": err.Error(), "restricted": true})
		}
		if err != nil {
			return web.Fail(err)
		}
	} else if plan.IsDayPackage() {
		quote, err := dayPackageBreakdown(r, plan, q)
		if err != nil {
			return web.JSON(map[string]any{"error": err.Error(), "restricted": errors.Is(err, inventory.ErrRestrictionBlocked)})
		}
		dayPackageQuote = &quote
	}
	units := []models.Unit{}
	if _, end, valid := ledger.DayUseBookingSlot(q.StartTime, q.Hours, q.EndTime, late); valid == nil {
		units, err = inventory.FreeDayUseUnits(r, prop.ID, q.UnitTypeID, q.Date, start, end, 0)
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"offers": offers, "units": units, "dayPackageQuote": dayPackageQuote})
}

func dayPackageBreakdown(r *web.Request, plan models.RatePlan, q Query) (inventory.PackageBreakdown, error) {
	if !q.OverrideStopSell || !guards.HasPermission(r, models.PermRatesOverride) {
		violations, err := inventory.CheckRestrictions(r, plan.ID, q.UnitTypeID, q.Date, q.Date.AddDays(1))
		if err != nil {
			return inventory.PackageBreakdown{}, err
		}
		if len(violations) != 0 {
			return inventory.PackageBreakdown{}, inventory.ErrRestrictionBlocked
		}
	}
	adults := q.Adults
	if adults < 1 {
		adults = 2
	}
	return inventory.QuoteDayPackage(r, plan, q.Date, adults, q.ChildAges)
}
