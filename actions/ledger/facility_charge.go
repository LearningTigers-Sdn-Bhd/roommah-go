package ledger

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

// FacilityCharge is what one booking charges. Posting and the quote both use it, so they always agree.
type FacilityCharge struct {
	Quantity   int             `json:"quantity"`
	UnitAmount numeric.Decimal `json:"unit_amount"`
	Amount     numeric.Decimal `json:"amount"`
	Tax        numeric.Decimal `json:"tax"`
	Total      numeric.Decimal `json:"total"`
	Breakdown  string          `json:"breakdown"`
	TaxLines   []FacilityTax   `json:"taxes"`
	taxes      []models.Tax
}

type FacilityTax struct {
	Name   string          `json:"name"`
	Amount numeric.Decimal `json:"amount"`
}

// facilityChargeFor prices a booking. ok is false for a booking charged by hand (no price).
func facilityChargeFor(ctx context.Context, prop *models.Property, f models.Facility, b models.FacilityBooking, folio models.Folio, posting bool) (FacilityCharge, bool, error) {
	if b.UnitAmount == nil {
		return FacilityCharge{}, false, nil
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("id", f.ChargeItemID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return FacilityCharge{}, false, err
	}
	taxes, err := facilityTaxes(ctx, prop, &item, folio, b, posting)
	if err != nil {
		return FacilityCharge{}, false, err
	}
	qty := f.RateBasis.Quantity(b.StartsAt, b.EndsAt, b.Quantity, f.BookedBy, b.Private)
	unit := b.UnitAmount.Round(2)
	res, err := access.CalculateTaxes(unit.Mul(numeric.FromInt(int64(qty))).Round(2), qty, taxes)
	if err != nil {
		return FacilityCharge{}, false, err
	}
	charge := FacilityCharge{
		Quantity: qty, UnitAmount: unit, Amount: res.Net.Round(2), Tax: numeric.MustParse("0.00"),
		Breakdown: f.RateBasis.Breakdown(b.StartsAt, b.EndsAt, b.Quantity, f.BookedBy, b.Private), taxes: taxes,
	}
	for _, comp := range res.Taxes {
		charge.Tax = charge.Tax.Add(comp.Amount.Round(2))
		charge.TaxLines = append(charge.TaxLines, FacilityTax{Name: comp.Name, Amount: comp.Amount.Round(2)})
	}
	charge.Total = charge.Amount.Add(charge.Tax)
	return charge, true, nil
}

// facilityTaxes follow the folio payer guest's nationality, else the event payer's, else the stay's guest.
// A company payer, or a guest with no foreign nationality, pays no foreign-only tax.
func facilityTaxes(ctx context.Context, prop *models.Property, item *models.ChargeItem, folio models.Folio, b models.FacilityBooking, posting bool) ([]models.Tax, error) {
	taxes, err := ItemTaxes(ctx, prop.ID, item)
	if err != nil || !slices.ContainsFunc(taxes, func(t models.Tax) bool { return t.ForeignGuestsOnly }) {
		return taxes, err
	}
	guestID := folio.PayerGuestID
	if guestID == nil && b.EventID != nil {
		event, err := model.Query[models.Event]().WhereEq("id", *b.EventID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return nil, err
		}
		guestID = event.PayerGuestID
	}
	if guestID == nil && folio.PayerCompanyID == nil && b.StayID != nil {
		stay, err := model.Query[models.Stay]().WhereEq("id", *b.StayID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return nil, err
		}
		return guestTaxes(ctx, prop, stay, taxes, nil, posting)
	}
	if guestID == nil {
		return stripForeignTaxes(taxes), nil
	}
	nationality, err := guestNationalityByID(ctx, prop.ID, *guestID)
	if err != nil || IsForeignNationality(nationality, prop.CountryCode) {
		return taxes, err
	}
	return stripForeignTaxes(taxes), nil
}

// facilityLineDescription is "{facility} · {from}–{to}", with the booking date added when it posts before that date.
func facilityLineDescription(f models.Facility, b models.FacilityBooking, businessDate date.Date) string {
	desc := f.Name + " · " + b.StartsAt + "–" + b.EndsAt
	if b.BookingDate.After(businessDate) {
		desc += " · " + b.BookingDate.Format("02 Jan")
	}
	return desc
}

// scheduledFacilityRows lists unposted priced live bookings on folio as Scheduled rows, matching posting amounts.
func scheduledFacilityRows(ctx context.Context, prop *models.Property, folio models.Folio, postedKeys map[string]bool) ([]FolioRow, numeric.Decimal, error) {
	bookings, err := db.Select[models.FacilityBooking](ctx, `
		select * from facility_bookings
		where property_id = ? and folio_id = ? and status <> 'cancelled' and unit_amount is not null
		order by booking_date, starts_at, id`, prop.ID, folio.ID)
	if err != nil {
		return nil, numeric.MustParse("0.00"), err
	}
	rows := []FolioRow{}
	total := numeric.MustParse("0.00")
	for _, b := range bookings {
		if postedKeys[b.PostingKey()] {
			continue
		}
		f, err := model.Query[models.Facility]().WhereEq("id", b.FacilityID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return nil, numeric.MustParse("0.00"), err
		}
		charge, priced, err := facilityChargeFor(ctx, prop, f, b, folio, false)
		if err != nil || !priced {
			if err != nil {
				return nil, numeric.MustParse("0.00"), err
			}
			continue
		}
		key := fmt.Sprintf("sched-facility-%d", b.ID)
		rows = append(rows, FolioRow{
			ID: key, State: "scheduled", Level: 0, ServiceDate: b.BookingDate.String(),
			Description: f.Name + " · " + b.StartsAt + "–" + b.EndsAt, Amount: charge.Amount.Round(2).String(),
			Tags: []models.Badge{{Value: "scheduled", Label: "Scheduled", Tone: models.ToneNeutral}},
		})
		for idx, tax := range charge.TaxLines {
			rows = append(rows, FolioRow{
				ID: fmt.Sprintf("%s-tax-%d", key, idx), State: "scheduled", Level: 1,
				ServiceDate: b.BookingDate.String(), Description: tax.Name, Amount: tax.Amount.Round(2).String(), Tags: []models.Badge{},
			})
		}
		total = total.Add(charge.Total)
	}
	return rows, total.Round(2), nil
}
