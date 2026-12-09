package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// FacilityBookingRow is one booking on a stay's or event's tab.
type FacilityBookingRow struct {
	ID          int64                        `json:"id"`
	FacilityID  int64                        `json:"facility_id"`
	Facility    string                       `json:"facility"`
	Kind        models.FacilityKind          `json:"kind"`
	BookedBy    models.FacilityBookedBy      `json:"booked_by"`
	BookingDate date.Date                    `json:"booking_date"`
	StartsAt    string                       `json:"starts_at"`
	EndsAt      string                       `json:"ends_at"`
	Quantity    int                          `json:"quantity"`
	Children    int                          `json:"children"`
	Private     bool                         `json:"private"`
	UnitAmount  *numeric.Decimal             `json:"unit_amount"`
	Status      models.FacilityBookingStatus `json:"status"`
	Notes       *string                      `json:"notes"`
	FolioID     int64                        `json:"folio_id"`
	FolioLabel  string                       `json:"folio_label"`
	Posted      bool                         `json:"posted"`
	Amount      *numeric.Decimal             `json:"amount" db:"-"`
	StatusBadge models.Badge                 `json:"status_badge" db:"-"`
}

// OwnerFacilityBookings lists the bookings of an event or stay: live first by date and time, cancelled last.
func OwnerFacilityBookings(ctx context.Context, prop *models.Property, column string, ownerID int64) ([]FacilityBookingRow, error) {
	rows, err := db.Select[FacilityBookingRow](ctx, `
		select b.id, b.facility_id, f.name as facility, f.kind, f.booked_by, b.booking_date, b.starts_at, b.ends_at, b.quantity,
			b.children, b.private, b.unit_amount, b.status, b.notes, b.folio_id,
			case when fo.stay_id is not null then 'Unit folio' when fo.master_stay_group_id is not null then 'Master folio'
				when fo.event_id is not null then 'Event folio' else 'Third-party folio' end || ' · ' || fo.number as folio_label,
			exists(select 1 from folio_lines l where l.idempotency_key = 'facility:' || b.id) as posted
		from facility_bookings b join facilities f on f.id = b.facility_id join folios fo on fo.id = b.folio_id
		where b.property_id = ? and b.`+column+` = ?
		order by (b.status = 'cancelled'), b.booking_date, b.starts_at, b.id`, prop.ID, ownerID)
	if err != nil {
		return nil, err
	}
	facilities := map[int64]models.Facility{}
	for i := range rows {
		r := &rows[i]
		r.StatusBadge = r.Status.Badge()
		if r.UnitAmount == nil {
			continue
		}
		f, ok := facilities[r.FacilityID]
		if !ok {
			if f, err = model.Query[models.Facility]().WhereEq("id", r.FacilityID).First(ctx); err != nil {
				return nil, err
			}
			facilities[r.FacilityID] = f
		}
		qty := f.RateBasis.Quantity(r.StartsAt, r.EndsAt, r.Quantity, f.BookedBy, r.Private)
		amount := r.UnitAmount.Mul(numeric.FromInt(int64(qty))).Round(2)
		r.Amount = &amount
	}
	return rows, nil
}

// FacilityQuote answers the Book Sheet: the price and tax, a refusal, and Tentative holds that overlap.
type FacilityQuote struct {
	Charge      *FacilityCharge  `json:"charge"`
	ListPrice   *numeric.Decimal `json:"list_price"`
	Refusal     string           `json:"refusal"`
	RefusalCode string           `json:"refusal_code"`
	Holds       []FacilityHold   `json:"holds"`
	PlacesLeft  *int             `json:"places_left"`
}

// QuoteFacilityBooking checks and prices a booking without saving it. bookingID leaves an edited booking out.
func QuoteFacilityBooking(ctx context.Context, prop *models.Property, eventID, stayID *int64, bookingID int64, input FacilityBookingInput) (FacilityQuote, error) {
	var quote FacilityQuote
	err := db.Transaction(ctx, func(ctx context.Context) error {
		f, err := lockFacility(ctx, prop.ID, input.FacilityID)
		if err != nil {
			return err
		}
		var owner facilityOwner
		if eventID != nil {
			owner, err = lockEventOwner(ctx, prop, *eventID)
		} else if stayID != nil {
			owner, err = lockStayOwner(ctx, prop, *stayID, f, input.ChargeTo)
		} else {
			err = errFolioNotOfOwner
		}
		if err != nil {
			return err
		}
		b := models.FacilityBooking{ID: bookingID, PropertyID: prop.ID, FacilityID: f.ID, EventID: owner.EventID, StayID: owner.StayID, Status: owner.bookingStatus()}
		quote.ListPrice, err = applyFacilityBookingInput(ctx, &b, owner, f, input, true)
		if err != nil {
			return err
		}
		if quote.Holds, err = facilityTentativeHolds(ctx, f, b.BookingDate, b.StartsAt, b.EndsAt, bookingID, owner.EventID); err != nil {
			return err
		}
		left, err := FacilityPlacesLeft(ctx, f, b.BookingDate, b.StartsAt, b.EndsAt)
		if err != nil {
			return err
		}
		quote.PlacesLeft = &left
		charge, priced, err := facilityChargeFor(ctx, prop, f, b, owner.Folio, false)
		if priced {
			quote.Charge = &charge
		}
		return err
	})
	if code := FacilityRefusalCode(err); code != "" {
		return FacilityQuote{Refusal: err.Error(), RefusalCode: code, Holds: []FacilityHold{}}, nil
	}
	if quote.Holds == nil {
		quote.Holds = []FacilityHold{}
	}
	return quote, err
}

// FindFacilityBooking loads one booking of the property, for redirects and pages.
func FindFacilityBooking(ctx context.Context, propertyID, bookingID int64) (models.FacilityBooking, error) {
	return model.Query[models.FacilityBooking]().WhereEq("property_id", propertyID).WhereEq("id", bookingID).First(ctx)
}
