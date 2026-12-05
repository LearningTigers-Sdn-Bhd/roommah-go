package channels

import (
	"context"
	"fmt"

	"app/actions/core"
	"app/models"
	"app/notifications"
)

func NotifyChannelBookingReceived(ctx context.Context, prop *models.Property, stay models.Stay, otaName string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("New %s booking %s", otaName, stay.Reference),
		Body:         fmt.Sprintf("Channel booking %s arrived for %s to %s.", stay.Reference, stay.ArrivalDate, stay.DepartureDate),
		ActionLabel:  "View stay",
		ActionURL:    fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifChannelBookingReceived, recipients, payload, notifications.ChannelEvent{
		StayID: new(stay.ID), StaffEventPayload: payload,
	})
}

func NotifyChannelBookingCancelled(ctx context.Context, prop *models.Property, stay models.Stay, otaName string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("%s booking cancelled: %s", otaName, stay.Reference),
		Body:         fmt.Sprintf("Channel booking %s (%s to %s) was cancelled by the channel.", stay.Reference, stay.ArrivalDate, stay.DepartureDate),
		ActionLabel:  "View stay",
		ActionURL:    fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifChannelBookingCancelled, recipients, payload, notifications.ChannelEvent{
		StayID: new(stay.ID), StaffEventPayload: payload,
	})
}

func NotifyChannelOverbooking(ctx context.Context, prop *models.Property, stay models.Stay, otaName string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Overbooking on %s: %s", otaName, stay.Reference),
		Body:         fmt.Sprintf("Booking %s (%s to %s) arrived with no free unit and was saved unassigned. Assign a unit immediately.", stay.Reference, stay.ArrivalDate, stay.DepartureDate),
		ActionLabel:  "Assign unit",
		ActionURL:    fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifChannelOverbooking, recipients, payload, notifications.ChannelEvent{
		StayID: new(stay.ID), StaffEventPayload: payload,
	})
}

func NotifyChannelAlert(ctx context.Context, prop *models.Property, ev models.ChannelAlertEvent, externalBookingID string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "OTA booking not matched",
		Body:         fmt.Sprintf("Booking %s raised %s. Review channel mappings and retry.", externalBookingID, ev.Label()),
		ActionLabel:  "Open channel settings",
		ActionURL:    fmt.Sprintf("/p/%s/settings/channels", prop.Code),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, nil, models.NotifChannelAlert, recipients, payload, notifications.ChannelEvent{
		StaffEventPayload: payload,
	})
}
