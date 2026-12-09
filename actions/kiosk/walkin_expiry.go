package kiosk

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/events"
	"app/models"
)

func HasAnyCompletedPayment(ctx context.Context, propertyID, stayID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from payments p
			join folios f on f.id = p.folio_id and f.property_id = p.property_id
			where p.property_id = ? and f.stay_id = ? and p.status = 'completed'
		)
	`, propertyID, stayID)
}

func IsWalkInHoldExpired(ctx context.Context, propertyID int64, stay models.Stay) (bool, error) {
	if stay.KioskWalkInExpiresAt == nil || date.Now(ctx).Before(*stay.KioskWalkInExpiresAt) {
		return false, nil
	}
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCancelled {
		return false, nil
	}
	paid, err := HasAnyCompletedPayment(ctx, propertyID, stay.ID)
	if err != nil {
		return false, err
	}
	return !paid, nil
}

func IsExpiredWalkInReference(ctx context.Context, propertyID int64, lowerRef string) (bool, error) {
	stay, err := db.SelectOne[models.Stay](ctx, `
		select * from stays where property_id = ? and lower(reference) = ?
		  and kiosk_walk_in_expires_at is not null and kiosk_walk_in_expires_at <= ?
		order by id desc limit 1
	`, propertyID, lowerRef, date.Now(ctx))
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return IsWalkInHoldExpired(ctx, propertyID, stay)
}

// ReleaseExpiredWalkInHolds cancels unpaid kiosk walk-in holds past their 10-minute expiry without fee.
func ReleaseExpiredWalkInHolds(ctx context.Context) error {
	now := date.Now(ctx)
	stays, err := db.Select[models.Stay](ctx, `
		select * from stays
		where status = 'confirmed'
		  and kiosk_walk_in_expires_at is not null
		  and kiosk_walk_in_released_at is null
		  and kiosk_walk_in_expires_at <= ?
		order by id asc
	`, now)
	if err != nil {
		return err
	}
	for _, s := range stays {
		if err := releaseOneExpiredWalkInHold(ctx, s.PropertyID, s.ID); err != nil {
			return err
		}
	}
	return nil
}

func releaseOneExpiredWalkInHold(ctx context.Context, propertyID, stayID int64) error {
	released, err := db.TransactionValue(ctx, func(ctx context.Context) (*models.Stay, error) {
		stay, err := ledger.LockStay(ctx, propertyID, stayID)
		if err != nil {
			return nil, err
		}
		now := date.Now(ctx)
		if stay.Status != models.StayConfirmed || stay.KioskWalkInReleasedAt != nil ||
			stay.KioskWalkInExpiresAt == nil || now.Before(*stay.KioskWalkInExpiresAt) {
			return nil, nil
		}
		if _, err := db.Exec(ctx, "select id from folios where property_id = ? and stay_id = ? order by id for update", propertyID, stay.ID); err != nil {
			return nil, err
		}
		paid, err := HasAnyCompletedPayment(ctx, propertyID, stay.ID)
		if err != nil || paid {
			return nil, err
		}
		stay.Status = models.StayCancelled
		stay.CancelledAt = &now
		stay.KioskWalkInReleasedAt = &now
		if err := model.Save(ctx, &stay); err != nil {
			return nil, err
		}
		eventName := "kiosk.hold_expired"
		if stay.ConciergeWalkInKey != nil {
			eventName = "concierge.hold_expired"
		}
		if err := core.LogActivity(ctx, new(propertyID), nil, eventName, "stay", stay.ID, map[string]any{
			"kiosk_id": stay.KioskWalkInKioskID,
		}); err != nil {
			return nil, err
		}
		return &stay, nil
	})
	if err != nil || released == nil {
		return err
	}
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: released.PropertyID, UnitTypeID: released.UnitTypeID, Kind: models.ARIKindAvailability,
		From: released.ArrivalDate, To: released.DepartureDate.AddDays(-1),
	})
	return nil
}
