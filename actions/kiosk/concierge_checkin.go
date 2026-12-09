package kiosk

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/models"
)

func CheckInConciergeStay(ctx context.Context, prop *models.Property, stayID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := ledger.LockStay(ctx, prop.ID, stayID)
		if err != nil || stay.Status == models.StayCheckedIn {
			return err
		}
		if stay.Status != models.StayConfirmed {
			return &RefusalError{Code: "stay_not_confirmed", Status: 409, Message: "This booking is no longer open for check-in."}
		}
		if err := checkConciergeArrival(ctx, prop, stay); err != nil {
			return err
		}
		if err := validateConciergeIdentity(ctx, prop, stay); err != nil {
			return err
		}
		settings, err := guestapp.LoadConciergeSettings(ctx, prop)
		if err != nil {
			return err
		}
		due, err := checkInShortfall(ctx, prop, stay, settings.SecurityDepositAmount)
		if err != nil {
			return err
		}
		if due.Sign() > 0 {
			return &RefusalError{Code: "check_in_payment_due", Status: 409, Message: "Pay the amount due before checking in."}
		}
		if _, err := ledger.TransitionStayStatus(ctx, prop, nil, stay.ID, models.StayCheckedIn); err != nil {
			mapped := mapCheckInError(err).(*RefusalError)
			if mapped.Code == "server_error" {
				mapped.Message = "Your unit could not be assigned for check-in. Ask your host to confirm it is ready."
			}
			return mapped
		}
		return core.LogActivity(ctx, &prop.ID, nil, "concierge.checked_in", "stay", stay.ID, nil)
	})
}

func checkConciergeArrival(ctx context.Context, prop *models.Property, stay models.Stay) error {
	expired, err := IsWalkInHoldExpired(ctx, prop.ID, stay)
	if err != nil {
		return err
	}
	if expired {
		return refusalForEligibility("hold_expired")
	}
	if !CheckInTimeReached(ctx, prop, stay) {
		opens := CheckInOpensAt(ctx, prop, stay).Format("15:04 on 2 Jan 2006")
		return &RefusalError{Code: "check_in_time_not_reached", Status: 409, Message: "Check-in opens at " + opens + ". You can add your ID and sign your registration card now."}
	}
	if conciergeStayEnded(ctx, prop, stay) {
		return &RefusalError{Code: "stay_ended", Status: 409, Message: "Your departure date has arrived. Ask your host if you need to change the booking."}
	}
	return nil
}

func validateConciergeIdentity(ctx context.Context, prop *models.Property, stay models.Stay) error {
	photo, err := db.SelectOne[bool](ctx, `
		select exists (select 1 from guest_identity_documents where property_id = ? and guest_id = ?
			and nullif(front_scan_path, '') is not null and (doc_type <> 'mykad' or nullif(back_scan_path, '') is not null))
	`, prop.ID, stay.GuestID)
	if err != nil {
		return err
	}
	if !photo {
		return &RefusalError{Code: "id_photo_required", Status: 409, Message: "Upload a photo of your ID in pre-check-in. For MyKad, upload both sides."}
	}
	return validateSelfCheckInCard(ctx, prop, stay)
}

func conciergeStayEnded(ctx context.Context, p *models.Property, stay models.Stay) bool {
	today := core.PropertyToday(ctx, p.ID)
	if !stay.IsDayUse() {
		return !today.Before(stay.DepartureDate)
	}
	now := date.Now(ctx).In(core.PropertyLocation(ctx, p.ID))
	return today.After(stay.ArrivalDate) || (stay.DayUseEnd != nil && now.Hour()*60+now.Minute() >= *stay.DayUseEnd)
}
