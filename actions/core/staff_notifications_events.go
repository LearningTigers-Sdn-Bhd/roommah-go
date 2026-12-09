package core

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/notifications"
)

func NotifyNightAuditExceptions(ctx context.Context, prop *models.Property, actor *models.User, audit models.NightAudit, closedDate date.Date, posted, exceptions int) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermNightAuditRun, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := "/p/" + prop.Code + "/night-audit"
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Night audit completed with %d exception(s) for %s", exceptions, closedDate),
		Body:         fmt.Sprintf("Posted %d nightly charge(s) with %d exception(s) to review.", posted, exceptions),
		ActionLabel:  "Review night audit",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, nil, models.NotifNightAuditExceptions, recipients, payload, notifications.NightAuditExceptions{
		AuditID: audit.ID, StaffEventPayload: payload,
	})
}

func NotifyNightAuditFailed(ctx context.Context, prop *models.Property, actor *models.User, auditID int64, bizDate date.Date) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermNightAuditRun, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := "/p/" + prop.Code + "/night-audit"
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Night audit failed for %s", bizDate),
		Body:         fmt.Sprintf("The night audit for %s stopped before closing the day. Open the night audit screen to resume.", bizDate),
		ActionLabel:  "Open night audit",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, nil, models.NotifNightAuditFailed, recipients, payload, notifications.NightAuditFailed{
		AuditID: auditID, StaffEventPayload: payload,
	})
}

func NotifyOnlineBookingReceived(ctx context.Context, prop *models.Property, stay models.Stay) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("New online booking %s", stay.Reference),
		Body:         fmt.Sprintf("A guest booked %s online for %s to %s.", stay.Reference, stay.ArrivalDate, stay.DepartureDate),
		ActionLabel:  "View booking",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifOnlineBookingReceived, recipients, payload, notifications.OnlineBookingEvent{
		StayID: stay.ID, StaffEventPayload: payload,
	})
}

func NotifyOnlineBookingCancelled(ctx context.Context, prop *models.Property, stay models.Stay, refund numeric.Decimal) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "Guest cancelled an online booking",
		Body:         fmt.Sprintf("Booking %s was cancelled. Expected refund %s %s.", stay.Reference, prop.Currency, refund.Round(2).String()),
		ActionLabel:  "View stay",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifOnlineBookingCancelled, recipients, payload, notifications.OnlineBookingEvent{
		StayID: stay.ID, StaffEventPayload: payload,
	})
}

func NotifySelfCheckedIn(ctx context.Context, prop *models.Property, stay models.Stay, kioskName, roomNumber string) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsView, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	body := fmt.Sprintf("Booking %s checked in via kiosk %s.", stay.Reference, kioskName)
	if roomNumber != "" {
		body = fmt.Sprintf("Booking %s checked into %s via kiosk %s.", stay.Reference, roomNumber, kioskName)
	}
	return DispatchInAppNotification(ctx, prop.ID, models.NotifSelfCheckedIn, recipients,
		fmt.Sprintf("Kiosk check-in: %s", stay.Reference), body, fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID))
}

func NotifyWalkInBooked(ctx context.Context, prop *models.Property, stay models.Stay, kioskName string) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	return DispatchInAppNotification(ctx, prop.ID, models.NotifWalkInBooked, recipients,
		fmt.Sprintf("Kiosk walk-in: %s", stay.Reference),
		fmt.Sprintf("Walk-in booking %s created at kiosk %s for %s to %s.", stay.Reference, kioskName, stay.ArrivalDate, stay.DepartureDate),
		fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID))
}

func NotifyEInvoiceRejected(ctx context.Context, prop *models.Property, sub models.EInvoiceSubmission, reason string) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermEInvoiceManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	return DispatchInAppNotification(ctx, prop.ID, models.NotifEInvoiceRejected, recipients,
		fmt.Sprintf("E-invoice %s rejected", sub.Number),
		reason, "/p/"+prop.Code+"/einvoices")
}
