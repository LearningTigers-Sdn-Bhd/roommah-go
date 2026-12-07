package ratecalendar

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type CalendarChangeForm struct {
	RatePlanID        int64                      `json:"rate_plan_id"`
	UnitTypeID        int64                      `json:"unit_type_id"`
	From              date.Date                  `json:"from"`
	To                date.Date                  `json:"to"`
	Amount            *numeric.Decimal           `json:"amount"`
	OccupancyPrices   map[string]numeric.Decimal `json:"occupancy_prices"`
	MinStay           *int                       `json:"min_stay"`
	MaxStay           *int                       `json:"max_stay"`
	ClosedToArrival   *bool                      `json:"closed_to_arrival"`
	ClosedToDeparture *bool                      `json:"closed_to_departure"`
	StopSell          *bool                      `json:"stop_sell"`
}

func (f *CalendarChangeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RatePlanID, rule.Required),
		rule.Field(&f.UnitTypeID, rule.Required),
		rule.Field(&f.From, rule.Required),
		rule.Field(&f.To, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	from := prop.BusinessDate
	if raw := r.URL.Query().Get("from"); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil {
			return web.Invalid("from", "invalid start date")
		}
		from = parsed
	}
	to := from.AddDays(13)
	if raw := r.URL.Query().Get("to"); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil {
			return web.Invalid("to", "invalid end date")
		}
		to = parsed
	}

	cal, err := inventory.BuildRateCalendar(r, prop, from, to)
	if err != nil {
		if errors.Is(err, inventory.ErrRateRangeInvalid) || errors.Is(err, inventory.ErrCalendarRangeTooLong) {
			return web.Invalid("to", err.Error())
		}
		return web.Fail(err)
	}

	return inertia.Render("Rates/Calendar", inertia.Props{
		"calendar":  cal,
		"canManage": guards.HasPermission(r, models.PermRatesManage),
		"updateUrl": "/p/" + prop.Code + "/rates/calendar",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[CalendarChangeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.To.Before(form.From) {
		return web.Invalid("to", inventory.ErrRateRangeInvalid.Error())
	}
	var occupancy map[int]numeric.Decimal
	if form.OccupancyPrices != nil {
		occupancy = make(map[int]numeric.Decimal, len(form.OccupancyPrices))
	}
	for count, amount := range form.OccupancyPrices {
		adults, err := strconv.Atoi(count)
		if err != nil || adults < 1 || strconv.Itoa(adults) != count || amount.Sign() < 0 {
			return web.Invalid("occupancy_prices", "Use a positive guest count and a non-negative price.")
		}
		occupancy[adults] = amount
	}

	entries := make([]inventory.DailyRateEntry, 0, form.From.DaysUntil(form.To)+1)
	for d := form.From; !d.After(form.To); d = d.AddDays(1) {
		entries = append(entries, inventory.DailyRateEntry{
			Date:              d,
			Amount:            form.Amount,
			OccupancyPrices:   occupancy,
			MinStay:           form.MinStay,
			MaxStay:           form.MaxStay,
			ClosedToArrival:   form.ClosedToArrival,
			ClosedToDeparture: form.ClosedToDeparture,
			StopSell:          form.StopSell,
		})
	}

	prop := guards.CurrentProperty(r)
	if err := inventory.SaveDailyRates(r, prop, models.CurrentUser(r), form.RatePlanID, form.UnitTypeID, entries); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrDerivedRateHasNoOwnPrices) {
			return web.Invalid("amount", err.Error())
		}
		if errors.Is(err, inventory.ErrRatePlanArchived) || errors.Is(err, inventory.ErrRateUnitTypeNotLinked) || errors.Is(err, inventory.ErrRateMinExceedsMax) {
			return web.Invalid("rate_plan_id", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/calendar").With("status", "Rates updated.")
}
