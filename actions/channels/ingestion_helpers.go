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
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

func computeOTANightPrices(arrival, departure date.Date, room parsedChannexRoom) map[date.Date]numeric.Decimal {
	nights := arrival.DaysUntil(departure)
	out := make(map[date.Date]numeric.Decimal, nights)
	if nights <= 0 {
		return out
	}
	allDaysPresent := len(room.Days) >= nights
	if allDaysPresent {
		for d := arrival; d.Before(departure); d = d.AddDays(1) {
			if amt, ok := room.Days[d]; ok {
				out[d] = amt.Round(2)
			} else {
				allDaysPresent = false
				break
			}
		}
		if allDaysPresent {
			return out
		}
	}
	perNight := room.Amount.Div(numeric.FromInt(int64(nights)), 2).Round(2)
	running := numeric.MustParse("0.00")
	for i := 0; i < nights; i++ {
		d := arrival.AddDays(i)
		if i == nights-1 {
			rem := room.Amount.Sub(running).Round(2)
			if rem.Sign() < 0 {
				rem = numeric.MustParse("0.00")
			}
			out[d] = rem
		} else {
			out[d] = perNight
			running = running.Add(perNight).Round(2)
		}
	}
	return out
}

func resolveChannelRatePlanMapping(ctx context.Context, prop *models.Property, rev *models.ChannelBookingRevision, room parsedChannexRoom) (models.ChannelRatePlanMapping, error) {
	if room.RatePlanID == "" {
		_ = RecordChannelAlert(ctx, prop.ID, rev.ChannelPropertyID, models.AlertBookingUnmappedRate, new(rev.ExternalBookingID), new(rev.RevisionID), rev.Payload)
		_ = NotifyChannelAlert(ctx, prop, models.AlertBookingUnmappedRate, rev.ExternalBookingID)
		return models.ChannelRatePlanMapping{}, errors.New("booking room has no rate_plan_id")
	}
	rpm, err := model.Query[models.ChannelRatePlanMapping]().
		WhereEq("channel_property_id", rev.ChannelPropertyID).
		WhereEq("external_rate_plan_id", room.RatePlanID).First(ctx)
	if db.IsNotFound(err) {
		_ = RecordChannelAlert(ctx, prop.ID, rev.ChannelPropertyID, models.AlertBookingUnmappedRate, new(rev.ExternalBookingID), new(rev.RevisionID), rev.Payload)
		_ = NotifyChannelAlert(ctx, prop, models.AlertBookingUnmappedRate, rev.ExternalBookingID)
		return models.ChannelRatePlanMapping{}, fmt.Errorf("unmapped Channex rate plan %s", room.RatePlanID)
	}
	return rpm, err
}

func findStayForExternalBooking(ctx context.Context, cpID int64, externalBookingID string) (models.Stay, bool, error) {
	prev, err := model.Query[models.ChannelBookingRevision]().
		WhereEq("channel_property_id", cpID).
		WhereEq("external_booking_id", externalBookingID).
		WhereNotNull("stay_id").
		OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return models.Stay{}, false, nil
	}
	if err != nil {
		return models.Stay{}, false, err
	}
	stay, err := model.Find[models.Stay](ctx, *prev.StayID)
	if db.IsNotFound(err) {
		return models.Stay{}, false, nil
	}
	return stay, err == nil, err
}

func ensureOTABookingSource(ctx context.Context, propID int64, otaName string) (models.BookingSource, error) {
	clean := strings.TrimSpace(otaName)
	if clean == "" {
		clean = "OTA"
	}
	existing, err := db.SelectOne[models.BookingSource](ctx, `
		select * from booking_sources
		where property_id = ? and lower(name) = lower(?) and deleted_at is null
		limit 1
	`, propID, clean)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.BookingSource{}, err
	}
	src := models.BookingSource{
		PropertyID: propID, Name: clean, Type: models.SourceOTA,
		IsSystem: true, IsActive: true, BadgeColor: "blue",
	}
	return src, model.Create(ctx, &src)
}

func postOTACollectedPaymentTx(ctx context.Context, prop *models.Property, stay models.Stay, revisionID string, parsed parsedChannexRevision) error {
	if parsed.PaymentCollect != "ota" || parsed.TotalAmount.Sign() <= 0 {
		return nil
	}
	if err := ledger.EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	alreadyPosted, err := db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(p.amount), 0)
		from payments p
		join folios f on f.id = p.folio_id
		where p.property_id = ? and f.stay_id = ? and p.method = 'ota_collected' and p.status = 'completed'
	`, prop.ID, stay.ID)
	if err != nil {
		return err
	}
	delta := parsed.TotalAmount.Sub(alreadyPosted).Round(2)
	if delta.Sign() <= 0 {
		return nil
	}

	lineKey := "ota-collected:" + revisionID
	if _, ok, err := ledger.FindRecordedPayment(ctx, prop.ID, stay.ID, lineKey); err != nil || ok {
		return err
	}
	if err := ledger.SeedPropertyDefaults(ctx, prop); err != nil {
		return err
	}
	methodCfg, err := model.Query[models.PaymentMethodConfig]().
		WhereEq("property_id", prop.ID).WhereEq("type", models.MethodOtaCollected).WhereEq("active", true).First(ctx)
	if db.IsNotFound(err) {
		return ledger.ErrMethodNotAvailable
	}
	if err != nil {
		return err
	}
	folio, err := ledger.FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return err
	}
	if folio.Status != models.FolioOpen {
		return ledger.ErrFolioNotOpen
	}
	ref := fmt.Sprintf("OTA collected · %s", parsed.OTAName)
	quote := ledger.PaymentQuoteResult{BillAmount: delta, TotalToCollect: delta}
	_, err = ledger.WritePaymentLedger(ctx, prop, nil, folio, stay.ID, &methodCfg, models.PaymentOtaCollected, methodCfg.Name, quote, ledger.RecordPaymentInput{
		PaymentMethodID: new(methodCfg.ID), Purpose: models.PurposeAdvance,
		Amount: delta, Reference: &ref, IdempotencyKey: lineKey,
	}, prop.BusinessDate, lineKey)
	return err
}

func recordOTAPaymentAlert(ctx context.Context, propID, cpID int64, bookingID, revID string, err error) {
	payload, _ := json.Marshal(map[string]any{"error": err.Error()})
	_ = RecordChannelAlert(ctx, propID, cpID, models.AlertOTAPaymentNotPosted, new(bookingID), new(revID), string(payload))
}
