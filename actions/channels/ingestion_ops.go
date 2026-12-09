package channels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

func applyChannexRevisionTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
) (models.Stay, int64, []dateSpan, error) {
	switch parsed.Kind {
	case models.RevisionCancelled:
		return applyChannexCancelTx(ctx, prop, rev, parsed)
	case models.RevisionModified:
		if len(parsed.Rooms) > 1 {
			return models.Stay{}, 0, nil, fmt.Errorf("this booking has %d units; Roommah imports one unit per booking, so add the stays by hand", len(parsed.Rooms))
		}
		return applyChannexModifyTx(ctx, prop, rev, parsed)
	default:
		return applyChannexNewTx(ctx, prop, rev, parsed)
	}
}

func applyChannexNewTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
) (models.Stay, int64, []dateSpan, error) {
	if existingStay, ok, err := findStayForExternalBooking(ctx, rev.ChannelPropertyID, rev.ExternalBookingID); err != nil {
		return models.Stay{}, 0, nil, err
	} else if ok {
		return existingStay, existingStay.UnitTypeID, nil, nil
	}

	if parsed.Currency != "" && !strings.EqualFold(parsed.Currency, prop.Currency) {
		return models.Stay{}, 0, nil, fmt.Errorf("booking currency %s does not match property currency %s", parsed.Currency, prop.Currency)
	}
	if !parsed.DepartureDate.After(parsed.ArrivalDate) || len(parsed.Rooms) == 0 {
		return models.Stay{}, 0, nil, errors.New("booking revision is missing valid dates or rooms")
	}

	expanded, isDorm, err := ExpandDormChannexRooms(ctx, prop, rev, parsed.Rooms)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if isDorm {
		return applyChannexNewDormTx(ctx, prop, rev, parsed, expanded)
	}
	if len(parsed.Rooms) > 1 {
		return models.Stay{}, 0, nil, fmt.Errorf("this booking has %d units; Roommah imports one unit per booking, so add the stays by hand", len(parsed.Rooms))
	}

	room := parsed.Rooms[0]
	rpm, err := resolveChannelRatePlanMapping(ctx, prop, rev, room)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if _, err := ledger.LockUnitType(ctx, prop.ID, rpm.UnitTypeID); err != nil {
		return models.Stay{}, 0, nil, err
	}

	source, err := ensureOTABookingSource(ctx, prop.ID, parsed.OTAName)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	guest, err := ledger.FindOrCreateGuest(ctx, prop.ID, parsed.GuestName, parsed.GuestEmail, parsed.GuestPhone, nil)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}

	assignedUnitID, overbooked, err := pickChannelUnitTx(ctx, prop.ID, rpm.UnitTypeID, parsed.ArrivalDate, parsed.DepartureDate)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	stay, err := createChannelStayRow(ctx, prop, rpm, source.ID, guest.ID, assignedUnitID, overbooked, parsed, room)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := ledger.ApplyChannelAutoAddOns(ctx, prop, stay); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := postOTACollectedPaymentTx(ctx, prop, stay, rev.RevisionID, parsed); err != nil {
		recordOTAPaymentAlert(ctx, prop.ID, rev.ChannelPropertyID, rev.ExternalBookingID, rev.RevisionID, err)
	}
	if err := ledger.RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCreated); err != nil {
		return models.Stay{}, 0, nil, err
	}
	notifyNewChannelStay(ctx, prop, rev, stay, overbooked, parsed.OTAName)
	return stay, stay.UnitTypeID, []dateSpan{{from: stay.ArrivalDate, to: stay.DepartureDate.AddDays(-1)}}, nil
}

func pickChannelUnitTx(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date) (*int64, bool, error) {
	freeUnits, err := inventory.FreeUnits(ctx, propertyID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, false, err
	}
	if len(freeUnits) > 0 {
		return new(freeUnits[0].ID), false, nil
	}
	return nil, true, nil
}

func notifyNewChannelStay(ctx context.Context, prop *models.Property, rev *models.ChannelBookingRevision, stay models.Stay, overbooked bool, otaName string) {
	if overbooked {
		payload, _ := json.Marshal(map[string]any{"stay_id": stay.ID, "reference": stay.Reference, "ota": otaName})
		_ = RecordChannelAlert(ctx, prop.ID, rev.ChannelPropertyID, models.AlertOverbooking, new(rev.ExternalBookingID), new(rev.RevisionID), string(payload))
		_ = NotifyChannelOverbooking(ctx, prop, stay, otaName)
		return
	}
	_ = NotifyChannelBookingReceived(ctx, prop, stay, otaName)
}

func applyChannexModifyTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
) (models.Stay, int64, []dateSpan, error) {
	stay, found, err := findStayForExternalBooking(ctx, rev.ChannelPropertyID, rev.ExternalBookingID)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if !found {
		return models.Stay{}, 0, nil, errors.New("earlier booking revision not yet ingested")
	}
	stay, err = ledger.LockStay(ctx, prop.ID, stay.ID)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if _, err := ledger.LockUnitType(ctx, prop.ID, stay.UnitTypeID); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if !parsed.DepartureDate.After(parsed.ArrivalDate) || len(parsed.Rooms) == 0 {
		return models.Stay{}, 0, nil, errors.New("modified revision is missing valid dates or rooms")
	}

	room := parsed.Rooms[0]
	oldArr, oldDep := stay.ArrivalDate, stay.DepartureDate
	stay.ArrivalDate = parsed.ArrivalDate
	stay.DepartureDate = parsed.DepartureDate
	stay.Adults = room.Adults
	stay.Children = room.Children

	if stay.UnitID != nil {
		free, err := inventory.IsUnitFreeExcludingStay(ctx, prop.ID, *stay.UnitID, stay.ID, parsed.ArrivalDate, parsed.DepartureDate)
		if err != nil {
			return models.Stay{}, 0, nil, err
		}
		if !free {
			stay.UnitID, stay.Overbooked = reassignOrOverbookTx(ctx, prop, rev, stay, parsed)
		}
	}
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := syncModifiedChannelNightsTx(ctx, prop, stay, parsed, room); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := postOTACollectedPaymentTx(ctx, prop, stay, rev.RevisionID, parsed); err != nil {
		recordOTAPaymentAlert(ctx, prop.ID, rev.ChannelPropertyID, rev.ExternalBookingID, rev.RevisionID, err)
	}
	if err := ledger.RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated); err != nil {
		return models.Stay{}, 0, nil, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), nil, "channel.booking_modified", "stay", stay.ID, map[string]any{
		"revision_id": rev.RevisionID, "arrival": stay.ArrivalDate.String(), "departure": stay.DepartureDate.String(),
	})

	spans := []dateSpan{
		{from: oldArr, to: oldDep.AddDays(-1)},
		{from: stay.ArrivalDate, to: stay.DepartureDate.AddDays(-1)},
	}
	return stay, stay.UnitTypeID, spans, nil
}

func applyChannexCancelTx(
	ctx context.Context,
	prop *models.Property,
	rev *models.ChannelBookingRevision,
	parsed parsedChannexRevision,
) (models.Stay, int64, []dateSpan, error) {
	stay, found, err := findStayForExternalBooking(ctx, rev.ChannelPropertyID, rev.ExternalBookingID)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if !found {
		return models.Stay{}, 0, nil, errors.New("earlier booking revision not yet ingested")
	}
	stay, err = ledger.LockStay(ctx, prop.ID, stay.ID)
	if err != nil {
		return models.Stay{}, 0, nil, err
	}
	if stay.Status == models.StayCancelled {
		return stay, stay.UnitTypeID, nil, nil
	}
	now := date.Now(ctx)
	prev := stay.Status
	stay.Status = models.StayCancelled
	stay.CancelledAt = &now
	stay.Overbooked = false
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if err := ledger.CancelEndedStayFacilityBookingsTx(ctx, prop, nil, stay.ID); err != nil {
		return models.Stay{}, 0, nil, err
	}
	if stay.StayGroupID != nil && stay.BedID != nil {
		_, _ = db.Exec(ctx, `
			update stays set status = 'cancelled', cancelled_at = ?, overbooked = false, updated_at = ?
			where property_id = ? and stay_group_id = ? and id <> ? and status <> 'cancelled'
		`, now, now, prop.ID, *stay.StayGroupID, stay.ID)
	}
	if err := ledger.RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCancelled); err != nil {
		return models.Stay{}, 0, nil, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), nil, "channel.booking_cancelled", "stay", stay.ID, map[string]any{
		"from": prev, "revision_id": rev.RevisionID,
	})
	_ = NotifyChannelBookingCancelled(ctx, prop, stay, parsed.OTAName)
	return stay, stay.UnitTypeID, []dateSpan{{from: stay.ArrivalDate, to: stay.DepartureDate.AddDays(-1)}}, nil
}

func syncModifiedChannelNightsTx(ctx context.Context, prop *models.Property, stay models.Stay, parsed parsedChannexRevision, room parsedChannexRoom) error {
	existing, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if err != nil {
		return err
	}
	byDate := make(map[date.Date]models.StayNight, len(existing))
	for _, n := range existing {
		byDate[n.Date] = n
	}

	nightPrices := computeOTANightPrices(parsed.ArrivalDate, parsed.DepartureDate, room)
	reason := fmt.Sprintf("Changed on %s", parsed.OTAName)

	// Delete only unposted nights outside the new range; posted folio lines are never edited or deleted.
	for _, n := range existing {
		if !n.Date.Before(parsed.ArrivalDate) && n.Date.Before(parsed.DepartureDate) {
			continue
		}
		posted, err := ledger.IsNightPosted(ctx, n.ID)
		if err != nil {
			return err
		}
		if !posted {
			if _, err := db.Exec(ctx, "delete from stay_nights where id = ? and stay_id = ?", n.ID, stay.ID); err != nil {
				return err
			}
		}
	}

	for d := parsed.ArrivalDate; d.Before(parsed.DepartureDate); d = d.AddDays(1) {
		price := nightPrices[d]
		if n, exists := byDate[d]; exists {
			if _, err := db.Exec(ctx, "update stay_nights set unit_id = ? where id = ?", stay.UnitID, n.ID); err != nil {
				return err
			}
			if !n.Amount.Equal(price) {
				if _, changed, _, err := ledger.ApplyNightPriceChange(ctx, prop, nil, stay, n, price, reason); err == nil && changed {
					_ = core.LogActivity(ctx, new(prop.ID), nil, "reservation.night_price_changed", "stay", stay.ID, map[string]any{
						"date": d.String(), "old_amount": n.Amount.String(), "new_amount": price.String(), "reason": reason,
					})
				}
			}
			continue
		}
		night := models.StayNight{
			StayID: stay.ID, Date: d, UnitID: stay.UnitID, RatePlanID: stay.RatePlanID,
			BaseAmount: price, Amount: price, OverrideAmount: &price, OverrideReason: &reason,
		}
		if err := model.Create(ctx, &night); err != nil {
			return err
		}
	}
	return nil
}

func reassignOrOverbookTx(ctx context.Context, prop *models.Property, rev *models.ChannelBookingRevision, stay models.Stay, parsed parsedChannexRevision) (*int64, bool) {
	freeUnits, err := inventory.FreeUnits(ctx, prop.ID, stay.UnitTypeID, parsed.ArrivalDate, parsed.DepartureDate)
	if err == nil && len(freeUnits) > 0 {
		return new(freeUnits[0].ID), false
	}
	payload, _ := json.Marshal(map[string]any{"stay_id": stay.ID, "reference": stay.Reference, "ota": parsed.OTAName})
	_ = RecordChannelAlert(ctx, prop.ID, rev.ChannelPropertyID, models.AlertOverbooking, new(rev.ExternalBookingID), new(rev.RevisionID), string(payload))
	_ = NotifyChannelOverbooking(ctx, prop, stay, parsed.OTAName)
	return nil, true
}

func createChannelStayRow(
	ctx context.Context,
	prop *models.Property,
	rpm models.ChannelRatePlanMapping,
	sourceID, guestID int64,
	unitID *int64,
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
		GuestID: guestID, UnitTypeID: rpm.UnitTypeID, UnitID: unitID, Overbooked: overbooked,
		RatePlanID: rpm.RatePlanID, BookingSourceID: new(sourceID), ExternalReference: &extRef,
		ArrivalDate: parsed.ArrivalDate, DepartureDate: parsed.DepartureDate,
		Adults: room.Adults, Children: room.Children, Status: models.StayConfirmed, Notes: parsed.Notes,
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
			StayID: stay.ID, Date: d, UnitID: unitID, RatePlanID: rpm.RatePlanID,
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
