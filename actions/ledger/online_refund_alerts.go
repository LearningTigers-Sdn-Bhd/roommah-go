package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
	"app/notifications"
)

// notifyOnlineRefundFailed tells staff who can refund that Curlec refused an online refund, so someone pays the guest
// another way or tries again. The problem text is safe to show and holds no guest details.
func notifyOnlineRefundFailed(ctx context.Context, prop *models.Property, gr models.GatewayRefund, problem string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermPaymentRefund, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	stayID, err := db.SelectOne[*int64](ctx, "select stay_id from folios where id = ? and property_id = ?", gr.FolioID, prop.ID)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/stays", prop.Code)
	if stayID != nil {
		actionURL = fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, *stayID)
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Online refund of %s %s failed", prop.Currency, gr.Amount.Round(2).String()),
		Body:         problem + " The guest has not been paid. Refund them another way, or try the online refund again.",
		ActionLabel:  "Open folio",
		ActionURL:    actionURL,
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, stayID, models.NotifOnlineRefundAttention, recipients, payload,
		notifications.OnlineRefundNeedsAttention{StayID: stayID, StaffEventPayload: payload})
}
