package portal

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrBookingClosed = errors.New("This booking can no longer be cancelled online. Contact the property.")
	ErrCutoffPassed  = errors.New("Free cancellation has ended. Send a cancellation request.")
	ErrBeforeCutoff  = errors.New("You can still cancel this booking for free.")
)

func CancelBooking(ctx context.Context, prop *models.Property, actor *models.User, companyID, groupID int64, request bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		company, err := lockActiveCompany(ctx, prop.ID, companyID, actor.ID)
		if err != nil {
			return err
		}
		group, err := lockBooking(ctx, prop.ID, company.ID, groupID)
		if err != nil {
			return err
		}
		if request && group.CancellationRequestedAt != nil {
			return nil
		}
		stays, err := db.Select[models.Stay](ctx, "select * from stays where property_id = ? and stay_group_id = ? order by id for update", prop.ID, group.ID)
		if err != nil {
			return err
		}
		canCancel, free := CancellationOptions(prop.BusinessDate, company, stays)
		switch {
		case !canCancel:
			return ErrBookingClosed
		case request && free:
			return ErrBeforeCutoff
		case !request && !free:
			return ErrCutoffPassed
		case request:
			return requestCancellation(ctx, prop, actor, &group)
		}
		ids := make([]int64, 0, len(stays))
		for _, stay := range stays {
			if stay.Status == models.StayConfirmed {
				ids = append(ids, stay.ID)
			}
		}
		if err := ledger.CancelCompanyPortalStays(ctx, prop, actor, ids); err != nil {
			return err
		}
		return ledger.NotifyPortalBooking(ctx, prop, actor, group, models.NotifPortalBookingCancelled)
	})
}

func CancellationOptions(today date.Date, company models.Company, stays []models.Stay) (bool, bool) {
	if company.Status != models.CompanyActive {
		return false, false
	}
	var arrival date.Date
	for _, stay := range stays {
		switch stay.Status {
		case models.StayConfirmed:
			if arrival.IsZero() || stay.ArrivalDate.Before(arrival) {
				arrival = stay.ArrivalDate
			}
		case models.StayCancelled:
		default:
			return false, false
		}
	}
	if arrival.IsZero() {
		return false, false
	}
	days := company.PortalCancelCutoffDays
	return true, days != nil && today.DaysUntil(arrival) >= *days
}

func requestCancellation(ctx context.Context, prop *models.Property, actor *models.User, group *models.StayGroup) error {
	group.CancellationRequestedAt, group.CancellationRequestedBy = new(date.Now(ctx)), &actor.ID
	if err := model.Save(ctx, group); err != nil {
		return err
	}
	if err := core.LogActivity(ctx, &prop.ID, actor, "portal.cancellation-requested", "stay_group", group.ID, nil); err != nil {
		return err
	}
	return ledger.NotifyPortalBooking(ctx, prop, actor, *group, models.NotifPortalCancellationRequested)
}
