package stayquotes

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
)

type QuoteForm struct {
	UnitTypeID    int64            `json:"unit_type_id"`
	RatePlanID    int64            `json:"rate_plan_id"`
	ArrivalDate   date.Date        `json:"arrival_date"`
	DepartureDate date.Date        `json:"departure_date"`
	Adults        int              `json:"adults"`
	Children      int              `json:"children"`
	ChildAges     []int            `json:"child_ages"`
	Beds          int              `json:"beds"`
	WholeUnit     bool             `json:"whole_unit"`
	OverrideTotal *numeric.Decimal `json:"override_total"`
}

func (f *QuoteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.RatePlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.ArrivalDate, rule.Required),
		rule.Field(&f.DepartureDate, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[QuoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	quote, err := ledger.QuoteBookingLine(r, prop, ledger.BookingLineQuoteInput{
		UnitTypeID:    form.UnitTypeID,
		RatePlanID:    form.RatePlanID,
		ArrivalDate:   form.ArrivalDate,
		DepartureDate: form.DepartureDate,
		Adults:        form.Adults,
		Children:      form.Children,
		ChildAges:     form.ChildAges,
		Beds:          form.Beds,
		WholeUnit:     form.WholeUnit,
		OverrideTotal: form.OverrideTotal,
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		switch {
		case errors.Is(err, inventory.ErrInvalidStayDates),
			errors.Is(err, inventory.ErrStayAdultsInvalid),
			errors.Is(err, inventory.ErrStayBedsInvalid),
			errors.Is(err, inventory.ErrRateMissing),
			errors.Is(err, inventory.ErrRatePlanMismatch),
			errors.Is(err, inventory.ErrDayUsePlan),
			errors.Is(err, inventory.ErrRatePlanArchived):
			return web.Invalid("rate_plan_id", err.Error())
		default:
			return web.Fail(err)
		}
	}
	return web.JSON(quote)
}
