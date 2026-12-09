// Package facilitybookings books, changes and redirects for facility bookings on a stay or an event.
package facilitybookings

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

const clock = "^([01][0-9]|2[0-3]):[0-5][0-9]$"

type Form struct {
	EventID     *int64           `json:"event_id"`
	StayID      *int64           `json:"stay_id"`
	FacilityID  int64            `json:"facility_id"`
	BookingDate date.Date        `json:"booking_date"`
	StartsAt    string           `json:"starts_at"`
	EndsAt      string           `json:"ends_at"`
	Quantity    int              `json:"quantity"`
	Children    int              `json:"children"`
	Private     bool             `json:"private"`
	UnitAmount  *numeric.Decimal `json:"unit_amount"`
	Notes       *string          `json:"notes"`
	ChargeTo    string           `json:"charge_to"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FacilityID, rule.Required),
		rule.Field(&f.BookingDate, rule.Required),
		rule.Field(&f.StartsAt, rule.Required, rule.Regex(clock)),
		rule.Field(&f.EndsAt, rule.Required, rule.Regex(clock)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(9999)),
		rule.Field(&f.Children, rule.Min(0), rule.Max(9999)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.ChargeTo, rule.Max(30)),
	)
}

// Input is the booking the form describes.
func (f Form) Input() ledger.FacilityBookingInput {
	return ledger.FacilityBookingInput{
		FacilityID: f.FacilityID, BookingDate: f.BookingDate, StartsAt: f.StartsAt, EndsAt: f.EndsAt,
		Quantity: f.Quantity, Children: f.Children, Private: f.Private, UnitAmount: f.UnitAmount, Notes: f.Notes, ChargeTo: f.ChargeTo,
	}
}

// Validate reads the form and refuses more children than people booked.
func Validate(r *web.Request) (Form, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return form, web.Fail(err)
	}
	if form.Children > form.Quantity {
		return form, web.Invalid("children", "Children cannot be more than the people booked.")
	}
	return form, nil
}

func Store(r *web.Request) *web.Response {
	form, fail := Validate(r)
	if fail != nil {
		return fail
	}
	prop, actor := guards.CurrentProperty(r), models.CurrentUser(r)
	var err error
	switch {
	case form.EventID != nil && form.StayID == nil:
		_, err = ledger.BookFacilityForEvent(r, prop, actor, *form.EventID, form.Input())
	case form.StayID != nil && form.EventID == nil:
		_, err = ledger.BookFacilityForStay(r, prop, actor, *form.StayID, form.Input())
	default:
		return web.Invalid("facility", "Book for one reservation or one event.")
	}
	return facilityresponses.Respond(r, err, OwnerPath(r, form.EventID, form.StayID), "Booked.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("booking")
	if err != nil {
		return web.Fail(err)
	}
	form, fail := Validate(r)
	if fail != nil {
		return fail
	}
	b, err := ledger.UpdateFacilityBooking(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.Input())
	return facilityresponses.Respond(r, err, OwnerPath(r, b.EventID, b.StayID), "Booking saved.")
}

// OwnerPath is the page that lists the bookings of an event or a stay.
func OwnerPath(r *web.Request, eventID, stayID *int64) string {
	if eventID != nil {
		return facilityresponses.Base(r) + "/events/" + facilityresponses.ID(*eventID)
	}
	if stayID != nil {
		return facilityresponses.Base(r) + "/stays/" + facilityresponses.ID(*stayID) + "/facilities"
	}
	return facilityresponses.Base(r)
}
