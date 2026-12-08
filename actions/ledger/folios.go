package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrFolioNotOpen        = errors.New("this folio is closed; reopen it first, then try again")
	ErrFolioNotClosed      = errors.New("only a closed folio can be reopened")
	ErrBalanceNotZero      = errors.New("folio balance must be 0.00 before closing")
	ErrVoidReasonRequired  = errors.New("a reason is required to void a folio")
	ErrFolioHasPayments    = errors.New("a folio with payments cannot be voided; reverse the charges and close it at 0.00")
	ErrOnlineRefundPending = errors.New("an online refund is pending Curlec confirmation; wait until it completes before closing")
	ErrLineIsChild         = errors.New("child tax lines reverse automatically with their parent charge")
	ErrAlreadyReversed     = errors.New("this folio line has already been reversed")
	ErrLineIsReversal      = errors.New("a reversal line cannot be reversed")
	ErrPaymentLine         = errors.New("payment lines cannot be reversed directly")
)

func FindOrCreateFolio(ctx context.Context, prop *models.Property, stay *models.Stay) (models.Folio, error) {
	folio, err := db.SelectOne[models.Folio](
		ctx,
		"select * from folios where stay_id = ? and property_id = ? and status <> 'voided' for update",
		stay.ID, prop.ID,
	)
	if err == nil {
		return folio, nil
	}
	if !db.IsNotFound(err) {
		return models.Folio{}, err
	}

	next, err := core.NextPropertySequence(ctx, "folios", prop.ID)
	if err != nil {
		return models.Folio{}, err
	}

	created := models.Folio{
		PropertyID: prop.ID,
		StayID:     &stay.ID,
		Number:     fmt.Sprintf("F-%s-%05d", prop.Code, next),
		Status:     models.FolioOpen,
	}
	if err := model.Create(ctx, &created); err != nil {
		return models.Folio{}, err
	}

	return created, nil
}

func CloseFolio(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return models.Folio{}, err
		}
		return closeLockedFolioTx(ctx, prop, actor, folio)
	})
}

func closeLockedFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio) (models.Folio, error) {
	if folio.Status != models.FolioOpen {
		return models.Folio{}, ErrFolioNotOpen
	}

	hasPendingRefund, err := db.SelectOne[bool](
		ctx, "select exists(select 1 from gateway_refund_allocations r join payments p on p.id = r.payment_id and p.property_id = r.property_id where p.folio_id = ? and r.status = 'pending')", folio.ID,
	)
	if err != nil {
		return models.Folio{}, err
	}
	if hasPendingRefund {
		return models.Folio{}, ErrOnlineRefundPending
	}

	balance, err := FolioBalance(ctx, folio.ID)
	if err != nil {
		return models.Folio{}, err
	}
	if !balance.IsZero() {
		return models.Folio{}, ErrBalanceNotZero
	}

	if folio.InvoiceNumber == nil {
		inv, err := core.NextFinancialDocumentNumber(ctx, prop, "invoices")
		if err != nil {
			return models.Folio{}, err
		}
		folio.InvoiceNumber = &inv
	}

	now := date.Now(ctx)
	folio.Status = models.FolioClosed
	folio.ClosedAt = &now
	if actor != nil {
		folio.ClosedBy = new(actor.ID)
	}
	if err := model.Save(ctx, &folio); err != nil {
		return models.Folio{}, err
	}

	err = core.LogActivity(ctx, new(prop.ID), actor, "folio.closed", "folio", folio.ID, map[string]any{
		"number":         folio.Number,
		"invoice_number": folio.InvoiceNumber,
	})
	if err != nil {
		return folio, err
	}
	if folio.StayID == nil {
		return folio, nil
	}
	stayID := *folio.StayID
	return folio, db.AfterCommit(ctx, func(ctx context.Context) error {
		// After commit: an e-invoice or accounting listener must never undo the close.
		return event.Dispatch(ctx, events.FolioClosed{PropertyID: prop.ID, StayID: stayID})
	})
}

func VoidFolio(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, reason string) (models.Folio, error) {
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		return models.Folio{}, ErrVoidReasonRequired
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
			return models.Folio{}, err
		}
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return models.Folio{}, err
		}
		if folio.Status != models.FolioOpen {
			return models.Folio{}, ErrFolioNotOpen
		}

		hasPendingRefund, err := db.SelectOne[bool](
			ctx, "select exists(select 1 from gateway_refund_allocations r join payments p on p.id = r.payment_id and p.property_id = r.property_id where p.folio_id = ? and r.status = 'pending')", folio.ID,
		)
		if err != nil {
			return models.Folio{}, err
		}
		if hasPendingRefund {
			return models.Folio{}, ErrOnlineRefundPending
		}

		balance, err := FolioBalance(ctx, folio.ID)
		if err != nil {
			return models.Folio{}, err
		}
		if !balance.IsZero() {
			return models.Folio{}, ErrBalanceNotZero
		}
		// Voiding hides the folio from statements, so it must never hold money that was taken.
		hasPayments, err := db.SelectOne[bool](ctx, "select exists(select 1 from payments where folio_id = ?)", folio.ID)
		if err != nil {
			return models.Folio{}, err
		}
		if hasPayments {
			return models.Folio{}, ErrFolioHasPayments
		}

		now := date.Now(ctx)
		folio.Status = models.FolioVoided
		folio.VoidedAt = &now
		if actor != nil {
			folio.VoidedBy = new(actor.ID)
		}
		folio.VoidReason = &cleanReason
		if err := model.Save(ctx, &folio); err != nil {
			return models.Folio{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "folio.voided", "folio", folio.ID, map[string]any{
			"number": folio.Number,
			"reason": cleanReason,
		})
		if err == nil {
			err = core.RecordSupportCorrection(ctx, prop, &folio, models.SupportFolioVoid, balance)
		}
		return folio, err
	})
}

func ReopenFolio(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return models.Folio{}, err
		}
		if folio.Status != models.FolioClosed {
			return models.Folio{}, ErrFolioNotClosed
		}

		held, err := FolioHasEInvoice(ctx, prop.ID, folio.ID)
		if err != nil {
			return models.Folio{}, err
		}
		if held {
			return models.Folio{}, ErrFolioHasEInvoice
		}

		folio.Status = models.FolioOpen
		folio.ClosedAt = nil
		folio.ClosedBy = nil
		if err := model.Save(ctx, &folio); err != nil {
			return models.Folio{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "folio.reopened", "folio", folio.ID, map[string]any{"number": folio.Number})
		return folio, err
	})
}

func ReverseFolioLine(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID int64) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return nil, err
		}
		return reverseLineOnFolioTx(ctx, prop, actor, folio, lineID)
	})
}

func ReverseFolioLineByID(ctx context.Context, prop *models.Property, actor *models.User, folioID, lineID int64) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, folioID)
		if err != nil {
			return nil, err
		}
		return reverseLineOnFolioTx(ctx, prop, actor, folio, lineID)
	})
}

func reverseLineOnFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, lineID int64) ([]models.FolioLine, error) {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return nil, err
	}
	if folio.Status != models.FolioOpen {
		return nil, ErrFolioNotOpen
	}
	line, err := model.Query[models.FolioLine]().WhereEq("id", lineID).WhereEq("folio_id", folio.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateLineReversible(ctx, line); err != nil {
		return nil, err
	}
	return writeLineReversals(ctx, prop, actor, folio.ID, line)
}

func lockActiveFolio(ctx context.Context, propertyID, stayID int64) (models.Folio, error) {
	return db.SelectOne[models.Folio](
		ctx,
		"select * from folios where stay_id = ? and property_id = ? and status <> 'voided' for update",
		stayID, propertyID,
	)
}

func validateLineReversible(ctx context.Context, line models.FolioLine) error {
	if line.ParentLineID != nil {
		return ErrLineIsChild
	}
	if line.ReversalOfID != nil {
		return ErrLineIsReversal
	}

	isPayment, err := db.SelectOne[bool](ctx, "select exists(select 1 from payments where folio_line_id = ?)", line.ID)
	if err != nil {
		return err
	}
	if isPayment {
		return ErrPaymentLine
	}

	reversed, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where reversal_of_id = ?)", line.ID)
	if err != nil {
		return err
	}
	if reversed {
		return ErrAlreadyReversed
	}

	return nil
}

func writeLineReversals(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, line models.FolioLine) ([]models.FolioLine, error) {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	return reverseLineTree(ctx, prop, userID, folioID, line, nil)
}

// Children of every depth follow their parent; a child on another folio reverses on its own folio (which must be open).
func reverseLineTree(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64) ([]models.FolioLine, error) {
	return reverseLineTreeWithGroup(ctx, prop, userID, folioID, line, parentID, nil)
}

func reverseLineTreeWithGroup(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64, transferGroup *string) ([]models.FolioLine, error) {
	return reverseLineTreeWithMeta(ctx, prop, userID, folioID, line, parentID, transferGroup, nil)
}

func reverseLineTreeWithMeta(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64, transferGroup *string, manualBatchID *int64) ([]models.FolioLine, error) {
	rev, err := reverseSingleLineWithBatchTx(ctx, prop, userID, folioID, line, parentID, transferGroup, manualBatchID)
	if err != nil {
		return nil, err
	}
	children, err := db.Select[models.FolioLine](ctx, `select * from folio_lines c where c.parent_line_id = ?
		and not exists (select 1 from folio_lines r where r.reversal_of_id = c.id) order by c.id`, line.ID)
	if err != nil {
		return nil, err
	}
	created := []models.FolioLine{rev}
	for _, child := range children {
		if child.FolioID != folioID {
			childFolio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, child.FolioID)
			if err != nil {
				return nil, err
			}
			if childFolio.Status != models.FolioOpen {
				return nil, ErrFolioNotOpen
			}
		}
		lines, err := reverseLineTreeWithMeta(ctx, prop, userID, child.FolioID, child, new(rev.ID), transferGroup, manualBatchID)
		if err != nil {
			return nil, err
		}
		created = append(created, lines...)
	}
	return created, nil
}

func reverseSingleLineTx(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64, transferGroup *string) (models.FolioLine, error) {
	return reverseSingleLineWithBatchTx(ctx, prop, userID, folioID, line, parentID, transferGroup, nil)
}

func reverseSingleLineWithBatchTx(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64, transferGroup *string, manualBatchID *int64) (models.FolioLine, error) {
	rev := models.FolioLine{
		FolioID:         folioID,
		ChargeItemID:    line.ChargeItemID,
		TaxID:           line.TaxID,
		Kind:            line.Kind,
		Description:     "Reversal: " + line.Description,
		Quantity:        line.Quantity,
		UnitAmount:      line.UnitAmount,
		Amount:          line.Amount.Neg().Round(2),
		PostingDate:     prop.BusinessDate,
		ServiceDate:     line.ServiceDate,
		SourceType:      line.SourceType,
		SourceID:        line.SourceID,
		ParentLineID:    parentID,
		ReversalOfID:    new(line.ID),
		TransferGroupID: transferGroup,
		Migrated:        line.Migrated,
		ManualBatchID:   manualBatchID,
		IdempotencyKey:  fmt.Sprintf("reverse:%d", line.ID),
		UserID:          userID,
	}
	err := model.Create(ctx, &rev)
	return rev, err
}
