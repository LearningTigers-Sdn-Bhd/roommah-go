package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var (
	ErrArInvoiceNotVoidable    = errors.New("Only an open invoice with no live credit notes can be voided. Void its credit notes first.")
	ErrArInvoiceHasAllocations = errors.New("Reverse all active allocations before voiding the invoice.")
	ErrArInvoiceAlreadyVoid    = errors.New("This AR document is already void.")
	ErrNoLiveArInvoice         = errors.New("This folio has no live AR invoice to void. Reopen the folio to correct its lines.")
)

func VoidArInvoice(ctx context.Context, prop *models.Property, actor *models.User, invoiceID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
			return err
		}
		invoice, err := lockArInvoice(ctx, prop.ID, invoiceID)
		if err != nil {
			return err
		}
		if err := ensureArBusinessDate(ctx, prop); err != nil {
			return err
		}
		return voidArDocumentTx(ctx, prop, actor, invoice)
	})
}

func voidArDocumentTx(ctx context.Context, prop *models.Property, actor *models.User, invoice models.ArInvoice) error {
	if invoice.Status == models.ArInvoiceVoid {
		return ErrArInvoiceAlreadyVoid
	}
	parent := invoice
	if invoice.Type == models.ArCreditNote {
		var err error
		parent, err = lockArInvoice(ctx, prop.ID, *invoice.CreditForInvoiceID)
		if err != nil {
			return err
		}
	} else {
		active, err := hasActiveArAllocations(ctx, invoice)
		if err != nil {
			return err
		}
		if active {
			return ErrArInvoiceHasAllocations
		}
		credits, err := arCreditTotal(ctx, invoice)
		if err != nil {
			return err
		}
		if invoice.Status != models.ArInvoiceOpen || !credits.IsZero() {
			return ErrArInvoiceNotVoidable
		}
	}
	if err := setArInvoiceStatusTx(ctx, invoice, models.ArInvoiceVoid); err != nil {
		return err
	}
	if invoice.Type == models.ArCreditNote {
		balance, err := arInvoiceBalance(ctx, parent)
		if err != nil {
			return err
		}
		if err := syncArInvoiceStatusTx(ctx, parent, balance); err != nil {
			return err
		}
	}
	if err := logArDocument(ctx, actor, invoice, "ar_invoice.voided"); err != nil {
		return err
	}
	return recordArVoidDuringSupport(ctx, prop, parent, invoice)
}

func recordArVoidDuringSupport(ctx context.Context, prop *models.Property, parent, invoice models.ArInvoice) error {
	if core.CurrentSupportSession(ctx) == nil || parent.FolioID == nil {
		return nil
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ?", prop.ID, *parent.FolioID)
	if err != nil {
		return err
	}
	return core.RecordSupportCorrection(ctx, prop, &folio, models.SupportFolioVoid, invoice.Amount)
}
