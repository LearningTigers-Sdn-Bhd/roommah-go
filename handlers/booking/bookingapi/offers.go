package bookingapi

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/booking"
)

type QuoteInput struct {
	Lines       []booking.BookingSelection `json:"lines"`
	Arrival     string                     `json:"arrival"`
	Departure   string                     `json:"departure"`
	Adults      int                        `json:"adults"`
	Children    int                        `json:"children"`
	Nationality string                     `json:"nationality"`
	UnitTypeID  int64                      `json:"unit_type_id"`
	RatePlanID  int64                      `json:"rate_plan_id"`
}

func (f QuoteInput) search() (booking.BookingSearch, error) {
	arrival, err := date.Parse(f.Arrival)
	if err != nil {
		return booking.BookingSearch{}, booking.ErrBookingDates
	}
	departure, err := date.Parse(f.Departure)
	if err != nil {
		return booking.BookingSearch{}, booking.ErrBookingDates
	}
	nationality := strings.ToUpper(strings.TrimSpace(f.Nationality))
	if nationality != "" && !countryCode(nationality) {
		return booking.BookingSearch{}, errors.New("Choose a two-letter nationality code.")
	}
	return booking.BookingSearch{Arrival: arrival, Departure: departure, Adults: f.Adults, Children: f.Children, Nationality: nationality}, nil
}

func countryCode(value string) bool {
	return len(value) == 2 && value[0] >= 'A' && value[0] <= 'Z' && value[1] >= 'A' && value[1] <= 'Z'
}

func Index(r *web.Request) *web.Response {
	form, err := r.Query[QuoteInput]()
	if err != nil {
		return web.Fail(err)
	}
	search, err := form.search()
	if err != nil {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", err.Error())
	}
	s := scope(r)
	offers, err := booking.SearchBookingOffers(r, &s.Property, s.Settings, search)
	if err != nil {
		return bookingError(err)
	}
	return web.JSON(map[string]any{"offers": offers, "currency": s.Property.Currency})
}

func Quote(r *web.Request) *web.Response {
	form, err := r.Bind[QuoteInput]()
	if err != nil {
		return web.Fail(err)
	}
	search, err := form.search()
	if err != nil {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", err.Error())
	}
	s := scope(r)
	selections := form.Lines
	if len(selections) == 0 {
		selections = []booking.BookingSelection{{UnitTypeID: form.UnitTypeID, RatePlanID: form.RatePlanID, Adults: form.Adults, Children: form.Children}}
	}
	quote, err := booking.QuoteBookingBasket(r, &s.Property, s.Settings, search, selections)
	if err != nil {
		return bookingError(err)
	}
	return web.JSON(quote)
}
