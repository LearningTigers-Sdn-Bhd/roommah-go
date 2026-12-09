package ledger

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type webhookBookingScope struct {
	group  *models.StayGroup
	holdID int64
	leadID int64
}

func RecordBookingWebhook(ctx context.Context, prop *models.Property, stay models.Stay, kind models.WebhookEvent) error {
	return recordBookingWebhook(ctx, prop, stay, kind, nil)
}

func recordBookingWebhook(ctx context.Context, prop *models.Property, stay models.Stay, kind models.WebhookEvent, welcome map[string]any) error {
	if stay.TestBooking {
		return nil
	}

	var subject string
	return core.SnapshotWebhookForSubject(ctx, prop.ID, kind, func(ctx context.Context) (any, error) {
		scope, err := findWebhookBookingScope(ctx, prop.ID, stay)
		if err != nil {
			return nil, err
		}
		booking, err := buildWebhookBooking(ctx, prop, stay, scope)
		if err != nil {
			return nil, err
		}
		data := map[string]any{"booking": booking}
		switch kind {
		case models.WebhookStayCheckedIn, models.WebhookStayCheckedOut, models.WebhookStayWelcomeReady:
			data["unit_id"] = stay.ID
		default:
			subject = scope.subject()
		}
		if welcome != nil {
			data["stay"] = welcome
		}
		return data, nil
	}, func() string { return subject })
}

func findWebhookBookingScope(ctx context.Context, propertyID int64, stay models.Stay) (webhookBookingScope, error) {
	scope := webhookBookingScope{leadID: stay.ID}
	if stay.StayGroupID != nil {
		group, err := model.Query[models.StayGroup]().WhereEq("property_id", propertyID).WhereEq("id", *stay.StayGroupID).First(ctx)
		scope.group = &group
		return scope, err
	}
	type hold struct {
		ID     int64
		StayID int64
	}
	row, err := db.SelectOne[hold](ctx, `
		select h.id, h.stay_id from booking_holds h
		where h.property_id = ? and h.stay_id is not null
		and (h.stay_id = ? or exists (
			select 1 from booking_hold_units u where u.booking_hold_id = h.id and u.stay_id = ?
		))
		limit 1
	`, propertyID, stay.ID, stay.ID)
	if db.IsNotFound(err) {
		return scope, nil
	}
	scope.holdID, scope.leadID = row.ID, row.StayID
	return scope, err
}

func (s webhookBookingScope) subject() string {
	if s.group != nil {
		return "group:" + strconv.FormatInt(s.group.ID, 10)
	}
	if s.holdID != 0 {
		return "hold:" + strconv.FormatInt(s.holdID, 10)
	}
	return "stay:" + strconv.FormatInt(s.leadID, 10)
}

func (s webhookBookingScope) stays(ctx context.Context, propertyID int64) ([]models.Stay, error) {
	query := model.Query[models.Stay]().WhereEq("property_id", propertyID).OrderBy("id")
	switch {
	case s.group != nil:
		return query.WhereEq("stay_group_id", s.group.ID).Get(ctx)
	case s.holdID != 0:
		return query.WhereGroup(func(query *model.Builder[models.Stay]) *model.Builder[models.Stay] {
			return query.WhereRaw("id = ? or id in (select stay_id from booking_hold_units where booking_hold_id = ?)", s.leadID, s.holdID)
		}).Get(ctx)
	default:
		return query.WhereEq("id", s.leadID).Get(ctx)
	}
}

func buildWebhookBooking(ctx context.Context, prop *models.Property, eventStay models.Stay, scope webhookBookingScope) (map[string]any, error) {
	stays, err := scope.stays(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	if len(stays) == 0 {
		return nil, fmt.Errorf("no stays for webhook booking %d", eventStay.ID)
	}
	lead := stays[0]
	bookerID, source, external, reference := lead.GuestID, lead.BookingSourceID, lead.ExternalReference, lead.Reference
	var group map[string]any
	var companyID *int64
	if scope.group != nil {
		g := scope.group
		bookerID, source, external, reference, companyID = g.BookerID, g.BookingSourceID, g.ExternalReference, g.Reference, g.CompanyID
		group = map[string]any{"id": g.ID, "reference": g.Reference, "name": g.Name}
	}
	booker, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", bookerID).First(ctx)
	if err != nil {
		return nil, err
	}
	units, total, balance, err := webhookBookingUnits(ctx, prop.ID, stays)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"id": lead.ID, "reference": reference, "short_code": lead.ShortCode, "status": eventStay.Status,
		"source": source, "external_reference": external, "group": group, "company_id": companyID,
		"booker": core.WebhookGuest(booker), "currency": prop.Currency, "total": total.Round(2).String(),
		"balance": balance.Round(2).String(), "created_at": lead.CreatedAt, "units": units,
	}, nil
}

func webhookBookingUnits(ctx context.Context, propertyID int64, stays []models.Stay) ([]map[string]any, numeric.Decimal, numeric.Decimal, error) {
	ids := make([]int64, 0, len(stays))
	for _, stay := range stays {
		ids = append(ids, stay.ID)
	}
	type guestRow struct {
		models.Guest
		StayID int64
	}
	rows, err := db.Select[guestRow](ctx, `
		select g.*, sg.stay_id from stay_guests sg join guests g on g.id = sg.guest_id
		where g.property_id = ? and sg.stay_id = any(?) and g.anonymized_at is null and g.merged_into_id is null
		order by sg.stay_id, sg.is_primary desc, g.id
	`, propertyID, ids)
	if err != nil {
		return nil, numeric.Decimal{}, numeric.Decimal{}, err
	}
	byStay := make(map[int64][]map[string]any, len(stays))
	for _, row := range rows {
		byStay[row.StayID] = append(byStay[row.StayID], core.WebhookGuest(row.Guest))
	}
	units := make([]map[string]any, 0, len(stays))
	for _, stay := range stays {
		guests := byStay[stay.ID]
		if guests == nil {
			guests = []map[string]any{}
		}
		units = append(units, map[string]any{
			"id": stay.ID, "arrival_date": stay.ArrivalDate, "departure_date": stay.DepartureDate,
			"checked_in_at": stay.CheckedInAt, "checked_out_at": stay.CheckedOutAt, "day_use_start": stay.DayUseStart, "day_use_end": stay.DayUseEnd,
			"adults": stay.Adults, "children": stay.Children, "unit_type_id": stay.UnitTypeID, "rate_plan_id": stay.RatePlanID,
			"unit_id": stay.UnitID, "bed_id": stay.BedID, "status": stay.Status, "guests": guests,
		})
	}
	money, err := db.SelectOne[struct{ Total, Balance numeric.Decimal }](ctx, `
		select
			(select coalesce(sum(amount), 0) from stay_nights where stay_id = any(?))
			  + (select coalesce(sum(day_use_amount), 0) from stays where property_id = ? and id = any(?)) as total,
			(select coalesce(sum(l.amount), 0) from folio_lines l join folios f on f.id = l.folio_id
			 where f.property_id = ? and (f.stay_id = any(?) or (coalesce(f.master_stay_group_id, f.third_party_stay_group_id) = ? and f.stay_id is null))) as balance
	`, ids, propertyID, ids, propertyID, ids, stays[0].StayGroupID)
	return units, money.Total, money.Balance, err
}
