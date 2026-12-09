package facilitybookingquotes

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilitybookings"
)

type quoteForm struct {
	facilitybookings.Form
	BookingID int64 `json:"booking_id"`
}

// Store answers the Book Sheet with the server's price, tax, refusal and Tentative holds.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[quoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Children > form.Quantity {
		return web.JSON(ledger.FacilityQuote{Refusal: "Children cannot be more than the people booked.", RefusalCode: "children_over_quantity", Holds: []ledger.FacilityHold{}})
	}
	quote, err := ledger.QuoteFacilityBooking(r, guards.CurrentProperty(r), form.EventID, form.StayID, form.BookingID, form.Input())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(quote)
}
