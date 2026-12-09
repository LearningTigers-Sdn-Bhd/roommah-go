package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func createEventFolio(ctx context.Context, prop *models.Property, event models.Event) (models.Folio, error) {
	next, err := core.NextPropertySequence(ctx, "folios", prop.ID)
	if err != nil {
		return models.Folio{}, err
	}
	folio := models.Folio{
		PropertyID: prop.ID, EventID: &event.ID, Number: fmt.Sprintf("F-%s-%05d", prop.Code, next), Status: models.FolioOpen,
		PayerGuestID: event.PayerGuestID, PayerCompanyID: event.PayerCompanyID,
	}
	return folio, model.Create(ctx, &folio)
}

// eventFolio is the event's one folio that is not Voided.
func eventFolio(ctx context.Context, propertyID, eventID int64, lock bool) (models.Folio, error) {
	query := "select * from folios where property_id = ? and event_id = ? and status <> 'voided'"
	if lock {
		query += " for update"
	}
	return db.SelectOne[models.Folio](ctx, query, propertyID, eventID)
}

// EventFolio loads the event's folio for display.
func EventFolio(ctx context.Context, propertyID, eventID int64) (models.Folio, error) {
	return eventFolio(ctx, propertyID, eventID, false)
}

// PostEventCharge posts a staff charge and its tax on the event folio, with no unit and no routing.
func PostEventCharge(ctx context.Context, prop *models.Property, actor *models.User, eventID int64, input ManualChargeInput) ([]models.FolioLine, error) {
	serviceDate, key, err := manualChargeDateAndKey(prop, input)
	if err != nil {
		return nil, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return nil, err
		}
		folio, err := eventFolio(ctx, prop.ID, eventID, true)
		if err != nil {
			return nil, err
		}
		if replay, ok, err := findReplayedEventCharge(ctx, folio, key); err != nil || ok {
			return replay, err
		}
		if folio.Status != models.FolioOpen {
			return nil, ErrFolioNotOpen
		}
		item, desc, unitAmt, err := resolveManualChargeItem(ctx, prop.ID, input)
		if err != nil {
			return nil, err
		}
		taxes, err := facilityTaxes(ctx, prop, item, folio, models.FacilityBooking{EventID: &eventID}, true)
		if err != nil {
			return nil, err
		}
		lines, err := writeFolioChargeLines(ctx, prop, actor, folio.ID, "event", eventID, item, desc, input.Quantity, unitAmt, serviceDate, key, taxes)
		if err != nil {
			return nil, err
		}
		return lines, core.LogActivity(ctx, new(prop.ID), actor, "folio.charge_posted", "event", eventID, map[string]any{
			"folio_id": folio.ID, "description": desc, "quantity": input.Quantity, "unit_amount": unitAmt.String(),
		})
	})
}

func findReplayedEventCharge(ctx context.Context, folio models.Folio, key string) ([]models.FolioLine, bool, error) {
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if line.FolioID != folio.ID {
		return nil, false, ErrChargeIdempotencyMismatch
	}
	children, err := model.Query[models.FolioLine]().WhereEq("parent_line_id", line.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, false, err
	}
	return append([]models.FolioLine{line}, children...), true, nil
}

// RecordEventPayment records a payment on the event folio: an advance before the event starts, a settlement from
// its first day. A security deposit is refused.
func RecordEventPayment(ctx context.Context, prop *models.Property, actor *models.User, eventID int64, input RecordPaymentInput) (PaymentResult, error) {
	if input.Purpose == models.PurposeSecurityDeposit {
		return PaymentResult{}, errEventPaymentPurpose
	}
	if err := validatePaymentInput(prop, input); err != nil {
		return PaymentResult{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PaymentResult{}, err
		}
		event, err := lockEvent(ctx, prop.ID, eventID)
		if err != nil {
			return PaymentResult{}, err
		}
		folio, err := eventFolio(ctx, prop.ID, event.ID, true)
		if err != nil {
			return PaymentResult{}, err
		}
		key := "payment:" + strings.TrimSpace(input.IdempotencyKey)
		if replay, exists, err := recordedFolioPayment(ctx, prop.ID, folio, key); err != nil || exists {
			return replay, err
		}
		if folio.Status != models.FolioOpen {
			return PaymentResult{}, ErrFolioNotOpen
		}
		input.Purpose = models.PurposeSettlement
		if prop.BusinessDate.Before(event.StartsOn) {
			input.Purpose = models.PurposeAdvance
		}
		cfg, method, label, err := resolvePaymentMethod(ctx, prop.ID, input)
		if err != nil {
			return PaymentResult{}, err
		}
		if cfg != nil && (cfg.Type == models.MethodOtaCollected || cfg.Type == models.MethodOldSystem || cfg.Type == models.MethodDirectBill) {
			return PaymentResult{}, ErrMethodNotAvailable
		}
		if method == models.PaymentOnline {
			return PaymentResult{}, ErrMethodNotAvailable
		}
		quote, err := QuotePayment(ctx, prop, cfg, input.Amount)
		if err != nil {
			return PaymentResult{}, err
		}
		received := prop.BusinessDate
		if input.ReceivedOn != nil {
			received = *input.ReceivedOn
		}
		return WritePaymentLedger(ctx, prop, actor, folio, 0, cfg, method, label, quote, input, received, key)
	})
}

// CloseEventFolio closes the event folio at 0.00. A Confirmed event becomes Completed inside closeLockedFolioTx.
func CloseEventFolio(ctx context.Context, prop *models.Property, actor *models.User, eventID int64) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := eventFolio(ctx, prop.ID, eventID, true)
		if err != nil {
			return folio, err
		}
		return closeLockedFolioTx(ctx, prop, actor, folio)
	})
}

// ReopenEventFolio reopens the event folio. A Completed event becomes Confirmed again inside openFolioTx.
func ReopenEventFolio(ctx context.Context, prop *models.Property, actor *models.User, eventID int64) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := eventFolio(ctx, prop.ID, eventID, true)
		if err != nil {
			return folio, err
		}
		return reopenLockedFolioTx(ctx, prop, actor, folio)
	})
}

// SettleEventToCityLedger settles a company-payer event folio to AR, closing the folio and completing the event.
func SettleEventToCityLedger(ctx context.Context, prop *models.Property, actor *models.User, eventID int64) (models.ArInvoice, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ArInvoice, error) {
		folio, err := eventFolio(ctx, prop.ID, eventID, true)
		if err != nil {
			return models.ArInvoice{}, err
		}
		return settleCityLedgerTx(ctx, prop, actor, folio)
	})
}

// ReverseEventLine reverses a charge line on the event folio.
func ReverseEventLine(ctx context.Context, prop *models.Property, actor *models.User, eventID, lineID int64) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		folio, err := eventFolio(ctx, prop.ID, eventID, true)
		if err != nil {
			return nil, err
		}
		return reverseLineOnFolioTx(ctx, prop, actor, folio, lineID)
	})
}
