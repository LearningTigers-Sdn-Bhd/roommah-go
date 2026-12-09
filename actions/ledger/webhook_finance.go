package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func recordPaymentWebhook(ctx context.Context, prop *models.Property, folio models.Folio, payment models.Payment, kind models.WebhookEvent) error {
	return recordFinanceWebhook(ctx, prop, folio, kind, "payment", map[string]any{
		"id": payment.ID, "folio_id": folio.ID, "folio_number": folio.Number, "stay_id": folio.StayID,
		"amount": payment.Amount.Round(2).String(), "currency": prop.Currency, "method": payment.Method,
		"purpose": payment.Purpose, "status": payment.Status, "reference": payment.Reference,
		"received_on": payment.ReceivedOn, "received_at": payment.ReceivedAt,
		"receipt_number": payment.ReceiptNumber, "refund_number": payment.RefundNumber,
		"refund_of_id": payment.RefundOfID, "refund_reason": payment.RefundReason,
	})
}

func recordFolioClosedWebhook(ctx context.Context, prop *models.Property, folio models.Folio) error {
	return recordFinanceWebhook(ctx, prop, folio, models.WebhookFolioClosed, "folio", map[string]any{
		"id": folio.ID, "stay_id": folio.StayID, "master_group_id": folio.MasterStayGroupID,
		"third_party_group_id": folio.ThirdPartyStayGroupID, "number": folio.Number, "invoice_number": folio.InvoiceNumber,
		"status": folio.Status, "balance": "0.00", "currency": prop.Currency, "closed_at": folio.ClosedAt,
	})
}

func recordFinanceWebhook(ctx context.Context, prop *models.Property, folio models.Folio, kind models.WebhookEvent, key string, payload map[string]any) error {
	return core.SnapshotWebhook(ctx, prop.ID, kind, func(ctx context.Context) (any, error) {
		stay, err := webhookFolioStay(ctx, prop.ID, folio)
		if err != nil || stay.TestBooking {
			return nil, err
		}
		var booking map[string]any
		if stay.ID != 0 {
			scope, err := findWebhookBookingScope(ctx, prop.ID, stay)
			if err != nil {
				return nil, err
			}
			booking, err = buildWebhookBooking(ctx, prop, stay, scope)
			if err != nil {
				return nil, err
			}
		}
		return map[string]any{key: payload, "booking": booking}, nil
	})
}

func webhookFolioStay(ctx context.Context, propertyID int64, folio models.Folio) (models.Stay, error) {
	query := model.Query[models.Stay]().WhereEq("property_id", propertyID)
	if folio.StayID != nil {
		return query.WhereEq("id", *folio.StayID).First(ctx)
	}
	groupID := folio.MasterStayGroupID
	if groupID == nil {
		groupID = folio.ThirdPartyStayGroupID
	}
	if groupID == nil {
		return models.Stay{}, nil
	}
	stay, err := query.WhereEq("stay_group_id", *groupID).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return models.Stay{}, nil
	}
	return stay, err
}
