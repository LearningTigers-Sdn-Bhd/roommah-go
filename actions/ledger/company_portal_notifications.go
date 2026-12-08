package ledger

import (
	"context"
	"fmt"

	"app/actions/core"
	"app/models"
	"app/notifications"
)

func NotifyPortalBooking(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, event models.NotificationType) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, actor)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name, Title: event.Label(),
		Body:        "Booking " + group.Reference,
		ActionLabel: "Open booking", ActionURL: fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, group.ID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, actor, nil, event, recipients, payload,
		notifications.CompanyPortalEvent{StaffEventPayload: payload})
}

func notifyPaymentSlipReceived(ctx context.Context, prop *models.Property, actor *models.User, proof models.PaymentProof) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermCityLedgerPayment, actor)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name, Title: models.NotifPaymentSlipReceived.Label(),
		Body:        fmt.Sprintf("A company submitted a %s %s payment slip.", prop.Currency, proof.Amount),
		ActionLabel: "Review payment slip",
		ActionURL:   fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/payments", prop.Code, *proof.CompanyID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, actor, nil, models.NotifPaymentSlipReceived, recipients, payload,
		notifications.CompanyPortalEvent{StaffEventPayload: payload})
}
