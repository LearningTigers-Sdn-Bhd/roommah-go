package channels

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

type parsedChannexGuest struct {
	Name    string
	Surname string
}

func (g parsedChannexGuest) FullName() string {
	return strings.TrimSpace(strings.TrimSpace(g.Name) + " " + strings.TrimSpace(g.Surname))
}

type ExpandedDormUnit struct {
	Mapping   models.ChannelRatePlanMapping
	Room      parsedChannexRoom
	GuestName string
}

// ExpandDormChannexRooms expands each dorm room entry into one bed entry per adult + child guest (excluding infants),
// splitting room amount and per-night prices floor-to-first and assigning guest names in order.
func ExpandDormChannexRooms(ctx context.Context, prop *models.Property, rev *models.ChannelBookingRevision, rooms []parsedChannexRoom) ([]ExpandedDormUnit, bool, error) {
	if len(rooms) == 0 {
		return nil, false, nil
	}
	mappings := make([]models.ChannelRatePlanMapping, len(rooms))
	isDorm := make([]bool, len(rooms))
	anyDorm := false
	for i, rm := range rooms {
		rpm, err := resolveChannelRatePlanMapping(ctx, prop, rev, rm)
		if err != nil {
			return nil, false, err
		}
		mappings[i] = rpm
		ut, err := model.Find[models.UnitType](ctx, rpm.UnitTypeID)
		if err != nil {
			return nil, false, err
		}
		if ut.IsBedType() {
			isDorm[i] = true
			anyDorm = true
		}
	}
	if !anyDorm {
		return nil, false, nil
	}
	var out []ExpandedDormUnit
	for i, rm := range rooms {
		if !isDorm[i] {
			out = append(out, ExpandedDormUnit{Mapping: mappings[i], Room: rm})
			continue
		}
		out = append(out, expandSingleDormRoom(mappings[i], rm)...)
	}
	return out, true, nil
}

func expandSingleDormRoom(rpm models.ChannelRatePlanMapping, rm parsedChannexRoom) []ExpandedDormUnit {
	beds := max(1, rm.Adults+rm.ChildrenOnly)
	amountParts := ledger.AllocateAmountFloorToFirst(rm.Amount, beds)
	daySplits := make(map[date.Date][]numeric.Decimal, len(rm.Days))
	for d, amt := range rm.Days {
		daySplits[d] = ledger.AllocateAmountFloorToFirst(amt, beds)
	}
	out := make([]ExpandedDormUnit, beds)
	for i := range beds {
		bedDays := make(map[date.Date]numeric.Decimal, len(rm.Days))
		for d, splits := range daySplits {
			bedDays[d] = splits[i]
		}
		guestName := ""
		if i < len(rm.Guests) {
			guestName = rm.Guests[i].FullName()
		}
		bedRoom := parsedChannexRoom{
			RoomTypeID: rm.RoomTypeID,
			RatePlanID: rm.RatePlanID,
			Amount:     amountParts[i],
			Days:       bedDays,
			Adults:     1,
			Children:   0,
		}
		out[i] = ExpandedDormUnit{Mapping: rpm, Room: bedRoom, GuestName: guestName}
	}
	return out
}

func applyChannexNewDormTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
	expanded []ExpandedDormUnit,
) (models.Stay, int64, []dateSpan, error) {
	source, err := ensureOTABookingSource(ctx, prop.ID, parsed.OTAName)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	booker, err := ledger.FindOrCreateGuest(ctx, prop.ID, parsed.GuestName, parsed.GuestEmail, parsed.GuestPhone, nil)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	groupID, err := createChannelDormGroupTx(ctx, prop, booker.ID, source.ID, parsed.UniqueID, len(expanded))
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	firstStay, err := ingestExpandedDormBedsTx(ctx, prop, rev, parsed, expanded, source.ID, booker, groupID)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := postOTACollectedPaymentTx(ctx, prop, firstStay, rev.RevisionID, parsed); err != nil {
		recordOTAPaymentAlert(ctx, prop.ID, rev.ChannelPropertyID, rev.ExternalBookingID, rev.RevisionID, err)
	}
	if err := ledger.RecordBookingWebhook(ctx, prop, firstStay, models.WebhookBookingCreated); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if !firstStay.Overbooked {
		_ = NotifyChannelBookingReceived(ctx, prop, firstStay, parsed.OTAName)
	}
	return firstStay, firstStay.UnitTypeID, []dateSpan{{from: firstStay.ArrivalDate, to: firstStay.DepartureDate.AddDays(-1)}}, nil
}

func createChannelDormGroupTx(ctx context.Context, prop *models.Property, bookerID, sourceID int64, uniqueID string, count int) (*int64, error) {
	if count <= 1 {
		return nil, nil
	}
	ref, err := ledger.NextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return nil, err
	}
	group := models.StayGroup{
		PropertyID: prop.ID, BookerID: bookerID, Reference: ref,
		BillingMode: models.BillingMasterPays, BookingSourceID: new(sourceID), ExternalReference: &uniqueID,
	}
	if err := model.Create(ctx, &group); err != nil {
		return nil, err
	}
	return &group.ID, nil
}

func ingestExpandedDormBedsTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
	expanded []ExpandedDormUnit,
	sourceID int64,
	booker models.Guest,
	groupID *int64,
) (models.Stay, error) {
	var firstStay models.Stay
	for i, item := range expanded {
		if _, err := ledger.LockUnitType(ctx, prop.ID, item.Mapping.UnitTypeID); err != nil {
			return models.Stay{}, err
		}
		guest := booker
		if item.GuestName != "" && !strings.EqualFold(item.GuestName, booker.Name) {
			g, gErr := ledger.FindOrCreateGuest(ctx, prop.ID, item.GuestName, nil, nil, nil)
			if gErr != nil {
				return models.Stay{}, gErr
			}
			guest = g
		}
		freeBeds, err := inventory.FreeBeds(ctx, prop.ID, item.Mapping.UnitTypeID, parsed.ArrivalDate, parsed.DepartureDate)
		if err != nil {
			return models.Stay{}, err
		}
		var bedID *int64
		overbooked := len(freeBeds) == 0
		if !overbooked {
			bedID = new(freeBeds[0].ID)
		}
		stay, err := createChannelBedStayRow(ctx, prop, item.Mapping, sourceID, guest.ID, groupID, bedID, overbooked, parsed, item.Room)
		if err != nil {
			return models.Stay{}, err
		}
		if err := ledger.ApplyChannelAutoAddOns(ctx, prop, stay); err != nil {
			return models.Stay{}, err
		}
		if overbooked {
			payload, _ := json.Marshal(map[string]any{"stay_id": stay.ID, "reference": stay.Reference, "ota": parsed.OTAName})
			_ = RecordChannelAlert(ctx, prop.ID, rev.ChannelPropertyID, models.AlertOverbooking, new(rev.ExternalBookingID), new(rev.RevisionID), string(payload))
			_ = NotifyChannelOverbooking(ctx, prop, stay, parsed.OTAName)
		}
		if i == 0 {
			firstStay = stay
		}
	}
	return firstStay, nil
}

func createChannelBedStayRow(
	ctx context.Context,
	prop *models.Property,
	rpm models.ChannelRatePlanMapping,
	sourceID, guestID int64,
	groupID, bedID *int64,
	overbooked bool,
	parsed parsedChannexRevision,
	room parsedChannexRoom,
) (models.Stay, error) {
	ref, err := ledger.NextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return models.Stay{}, err
	}
	shortCode, err := ledger.GenerateShortCode(ctx, prop.ID)
	if err != nil {
		return models.Stay{}, err
	}
	extRef := parsed.UniqueID
	stay := models.Stay{
		PropertyID: prop.ID, Reference: ref, ShortCode: &shortCode,
		GuestID: guestID, StayGroupID: groupID, UnitTypeID: rpm.UnitTypeID, BedID: bedID, Overbooked: overbooked,
		RatePlanID: rpm.RatePlanID, BookingSourceID: new(sourceID), ExternalReference: &extRef,
		ArrivalDate: parsed.ArrivalDate, DepartureDate: parsed.DepartureDate,
		Adults: 1, Children: 0, Status: models.StayConfirmed, Notes: parsed.Notes,
	}
	if err := model.Create(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	sg := models.StayGuest{StayID: stay.ID, GuestID: guestID, IsPrimary: true}
	if err := model.Create(ctx, &sg); err != nil {
		return models.Stay{}, err
	}
	reason := fmt.Sprintf("Booked on %s", parsed.OTAName)
	nightPrices := computeOTANightPrices(parsed.ArrivalDate, parsed.DepartureDate, room)
	for d := parsed.ArrivalDate; d.Before(parsed.DepartureDate); d = d.AddDays(1) {
		amt := nightPrices[d]
		night := models.StayNight{
			StayID: stay.ID, Date: d, BedID: bedID, RatePlanID: rpm.RatePlanID,
			BaseAmount: amt, Amount: amt, OverrideAmount: &amt, OverrideReason: &reason,
		}
		if err := model.Create(ctx, &night); err != nil {
			return models.Stay{}, err
		}
	}
	err = core.LogActivity(ctx, new(prop.ID), nil, "channel.booking_ingested", "stay", stay.ID, map[string]any{
		"reference": stay.Reference, "ota": parsed.OTAName, "overbooked": overbooked,
	})
	return stay, err
}
