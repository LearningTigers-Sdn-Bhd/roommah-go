package ratecalendar

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type CalendarChangeForm struct {
	RatePlanID        int64                   `json:"rate_plan_id"`
	UnitTypeID        int64                   `json:"unit_type_id"`
	From              date.Date               `json:"from"`
	To                date.Date               `json:"to"`
	Amount            *numeric.Decimal        `json:"amount"`
	OccupancyPrices   map[int]numeric.Decimal `json:"occupancy_prices"`
	MinStay           *int                    `json:"min_stay"`
	MaxStay           *int                    `json:"max_stay"`
	ClosedToArrival   *bool                   `json:"closed_to_arrival"`
	ClosedToDeparture *bool                   `json:"closed_to_departure"`
	StopSell          *bool                   `json:"stop_sell"`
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
	prop := appmiddleware.CurrentProperty(r)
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

	cal, err := actions.BuildRateCalendar(r, prop, from, to)
	if err != nil {
		if errors.Is(err, actions.ErrRateRangeInvalid) || errors.Is(err, actions.ErrCalendarRangeTooLong) {
			return web.Invalid("to", err.Error())
		}
		return web.Fail(err)
	}

	return inertia.Render("Rates/Calendar", inertia.Props{
		"calendar":  cal,
		"canManage": appmiddleware.HasPermission(r, models.PermRatesManage),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[CalendarChangeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.To.Before(form.From) {
		return web.Invalid("to", actions.ErrRateRangeInvalid.Error())
	}

	entries := make([]actions.DailyRateEntry, 0, form.From.DaysUntil(form.To)+1)
	for d := form.From; !d.After(form.To); d = d.AddDays(1) {
		entries = append(entries, actions.DailyRateEntry{
			Date:              d,
			Amount:            form.Amount,
			OccupancyPrices:   form.OccupancyPrices,
			MinStay:           form.MinStay,
			MaxStay:           form.MaxStay,
			ClosedToArrival:   form.ClosedToArrival,
			ClosedToDeparture: form.ClosedToDeparture,
			StopSell:          form.StopSell,
		})
	}

	prop := appmiddleware.CurrentProperty(r)
	if err := actions.SaveDailyRates(r, prop, models.CurrentUser(r), form.RatePlanID, form.UnitTypeID, entries); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrRatePlanArchived) || errors.Is(err, actions.ErrRateUnitTypeNotLinked) || errors.Is(err, actions.ErrRateMinExceedsMax) {
			return web.Invalid("rate_plan_id", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/calendar").With("status", "Rates updated.")
}
