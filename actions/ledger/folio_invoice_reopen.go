package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func CloseFolioByID(ctx context.Context, prop *models.Property, actor *models.User, folioID int64) (models.Folio, error) {
	return changeFolioByID(ctx, prop, actor, folioID, closeLockedFolioTx)
}

func ReopenFolioByID(ctx context.Context, prop *models.Property, actor *models.User, folioID int64) (models.Folio, error) {
	return changeFolioByID(ctx, prop, actor, folioID, reopenLockedFolioTx)
}

func changeFolioByID(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, change func(context.Context, *models.Property, *models.User, models.Folio) (models.Folio, error)) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return models.Folio{}, err
		}
		folio, err := db.SelectOne[models.Folio](ctx, `select * from folios where property_id = ? and id = ?
			and (master_stay_group_id is not null or third_party_stay_group_id is not null) for update`, prop.ID, folioID)
		if err != nil {
			return folio, err
		}
		return change(ctx, prop, actor, folio)
	})
}

func reopenLockedFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio) (models.Folio, error) {
	if err := checkFolioMayReopen(ctx, prop.ID, folio); err != nil {
		return folio, err
	}
	live, err := FolioHasArInvoice(ctx, prop.ID, folio.ID)
	if err != nil {
		return folio, err
	}
	if live {
		return folio, ErrFolioHasArInvoice
	}
	return openFolioTx(ctx, prop, actor, folio)
}

func checkFolioMayReopen(ctx context.Context, propertyID int64, folio models.Folio) error {
	if folio.Status != models.FolioClosed {
		return ErrFolioNotClosed
	}
	held, err := FolioHasEInvoice(ctx, propertyID, folio.ID)
	if err == nil && held {
		return ErrFolioHasEInvoice
	}
	return err
}

func openFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio) (models.Folio, error) {
	folio.Status, folio.ClosedAt, folio.ClosedBy = models.FolioOpen, nil, nil
	if err := model.Save(ctx, &folio); err != nil {
		return folio, err
	}
	if folio.EventID != nil {
		event, err := lockEvent(ctx, prop.ID, *folio.EventID)
		if err != nil {
			return folio, err
		}
		if event.Status == models.EventCompleted {
			if err := setEventStatusTx(ctx, prop, actor, &event, models.EventConfirmed, "events.reopened"); err != nil {
				return folio, err
			}
		}
	}
	return folio, core.LogActivity(ctx, &prop.ID, actor, "folio.reopened", "folio", folio.ID, map[string]any{"number": folio.Number})
}

func VoidInvoiceAndReopen(ctx context.Context, prop *models.Property, actor *models.User, folioID int64) (models.Folio, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Folio, error) {
		if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
			return models.Folio{}, err
		}
		folio, err := lockFolioByID(ctx, prop.ID, folioID)
		if err != nil {
			return folio, err
		}
		if err := checkFolioMayReopen(ctx, prop.ID, folio); err != nil {
			return folio, err
		}
		return voidInvoiceAndReopenTx(ctx, prop, actor, folio)
	})
}

func voidInvoiceAndReopenTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio) (models.Folio, error) {
	invoice, err := db.SelectOne[models.ArInvoice](ctx, `select * from ar_invoices
		where property_id = ? and folio_id = ? and type = 'invoice' and status <> 'void' for update`, prop.ID, folio.ID)
	if db.IsNotFound(err) {
		return folio, ErrNoLiveArInvoice
	}
	if err != nil {
		return folio, err
	}
	if err := ensureArBusinessDate(ctx, prop); err != nil {
		return folio, err
	}
	line, err := db.SelectOne[models.FolioLine](ctx, `select l.* from folio_lines l
		where l.folio_id = ? and l.source_type = ? and l.source_id = ? and l.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.folio_id = l.folio_id and r.reversal_of_id = l.id)`, folio.ID, CityLedgerSource, invoice.ID)
	if err != nil {
		return folio, err
	}
	if err := voidArDocumentTx(ctx, prop, actor, invoice); err != nil {
		return folio, err
	}
	folio, err = openFolioTx(ctx, prop, actor, folio)
	if err != nil {
		return folio, err
	}
	_, err = reverseSingleLineTx(ctx, prop, &actor.ID, folio.ID, line, nil, nil)
	return folio, err
}

func ReverseVoidedCityLedgerLine(ctx context.Context, prop *models.Property, actor *models.User, folioID, lineID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		folio, err := lockFolioByID(ctx, prop.ID, folioID)
		if err != nil {
			return err
		}
		_, err = db.SelectOne[int64](ctx, `select l.id from folio_lines l join ar_invoices a on a.id = l.source_id and a.folio_id = l.folio_id
			where a.property_id = ? and a.folio_id = ? and l.id = ? and l.source_type = 'city_ledger'
			and a.status = 'void' and l.reversal_of_id is null`, prop.ID, folioID, lineID)
		if err != nil {
			return err
		}
		_, err = reverseLineOnFolioTx(ctx, prop, actor, folio, lineID)
		return err
	})
}
