package einvoice

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func PrepareFolio(ctx context.Context, p *models.Property, actor *models.User, stayID int64, requestKey string) (models.EInvoiceSubmission, error) {
	return prepareFolio(ctx, p, actor, stayID, requestKey, nil)
}

func prepareFolio(ctx context.Context, p *models.Property, actor *models.User, stayID int64, requestKey string, guestBuyer *partyDetails) (models.EInvoiceSubmission, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.EInvoiceSubmission, error) {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return models.EInvoiceSubmission{}, err
		}
		folio, err := db.SelectOne[models.Folio](ctx, `
            select f.* from folios f join stays s on s.id = f.stay_id and s.property_id = f.property_id
            where f.property_id = ? and f.stay_id = ? and f.status <> 'voided' and not s.test_booking
            for update of f
        `, p.ID, stayID)
		if err != nil {
			return models.EInvoiceSubmission{}, err
		}
		if guestBuyer != nil && !guestInvoiceMonthOpen(ctx, p, folio) {
			return models.EInvoiceSubmission{}, ErrGuestInvoiceWindow
		}
		return prepareFolioTx(ctx, p, actor, folio, requestKey, guestBuyer)
	})
}

func prepareFolioTx(ctx context.Context, p *models.Property, actor *models.User, folio models.Folio, requestKey string, guestBuyer *partyDetails) (models.EInvoiceSubmission, error) {
	key := fmt.Sprintf("folio:%d:%s", folio.ID, requestKey)
	existing, err := ByFolio(ctx, p.ID, folio.ID)
	if err != nil || existing.ID != 0 {
		return existing, err
	}
	existing, err = byKey(ctx, p.ID, key)
	if err != nil || existing.ID != 0 {
		return existing, err
	}
	if folio.Status != models.FolioClosed {
		return models.EInvoiceSubmission{}, ErrDocument
	}
	settings, err := submissionSettings(ctx, p)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	var buyer partyDetails
	if guestBuyer != nil {
		buyer = *guestBuyer
	} else {
		guest, err := guestForFolio(ctx, p.ID, folio.ID)
		if err != nil {
			return models.EInvoiceSubmission{}, err
		}
		buyer, err = Buyer(ctx, p, guest)
		if err != nil {
			return models.EInvoiceSubmission{}, err
		}
	}
	lines, err := saleLines(ctx, p, folio)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	record := models.EInvoiceSubmission{FolioID: &folio.ID, Kind: models.EInvoiceInvoice, IdempotencyKey: key, RequestedByGuest: guestBuyer != nil}
	spec := invoiceSpec{Currency: p.Currency, Kind: record.Kind}
	return createSubmissionTx(ctx, p, settings, actor, record, spec, invoiceSnapshot{
		Buyer: buyer, Supplier: supplier(p, settings), Lines: lines, Class: "022",
	})
}

func submissionSettings(ctx context.Context, p *models.Property) (models.EInvoiceSetting, error) {
	enabled, err := Enabled(ctx, p)
	if err != nil {
		return models.EInvoiceSetting{}, err
	}
	settings, err := Settings(ctx, p.ID)
	if err != nil {
		return settings, err
	}
	if !enabled || !settings.Enabled {
		return settings, ErrUnavailable
	}
	if err := validateSupplier(ctx, p, settings); err != nil {
		return settings, err
	}
	if !Ready(ctx, p, settings) {
		return settings, ErrUnavailable
	}
	return settings, nil
}

func createSubmissionTx(ctx context.Context, p *models.Property, settings models.EInvoiceSetting, actor *models.User,
	record models.EInvoiceSubmission, spec invoiceSpec, snap invoiceSnapshot) (models.EInvoiceSubmission, error) {
	net, tax := totals(snap.Lines)
	if net.Add(tax).Sign() <= 0 || len(snap.Lines) == 0 {
		return record, ErrDocument
	}
	if spec.Number == "" {
		next, err := core.NextPropertySequence(ctx, "einvoices", p.ID)
		if err != nil {
			return record, err
		}
		spec.Number = fmt.Sprintf("EI%s%08d", strings.ReplaceAll(p.Code, "-", ""), next)
	}
	at := date.Now(ctx)
	snap.IssuedAt = at.UTC().Truncate(time.Second)
	path, err := signer(ctx, settings)
	if err != nil {
		return record, err
	}
	snap.Document, err = path.Sign(buildUBL(spec, snap), snap.IssuedAt)
	if err != nil {
		return record, err
	}
	payload, err := json.Marshal(snap)
	if err != nil {
		return record, err
	}
	record.SnapshotEncrypted, err = crypt.EncryptString(ctx, string(payload))
	if err != nil {
		return record, err
	}
	record.PropertyID, record.Number, record.Total = p.ID, spec.Number, net.Add(tax)
	record.Status, record.Sandbox, record.BuyerName, record.CreatedAt = models.EInvoicePreparing, settings.Sandbox, snap.Buyer.Name, at
	if actor != nil {
		record.CreatedBy = &actor.ID
	}
	if err := model.Create(ctx, &record); err != nil {
		return record, err
	}
	err = core.LogActivity(ctx, &p.ID, actor, "einvoice.prepared", "e_invoice_submission", record.ID,
		map[string]any{"kind": record.Kind, "number": record.Number})
	return record, err
}

func byKey(ctx context.Context, propertyID int64, key string) (models.EInvoiceSubmission, error) {
	row, err := model.Query[models.EInvoiceSubmission]().WhereEq("property_id", propertyID).WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return models.EInvoiceSubmission{}, nil
	}
	return row, err
}

func getSnapshot(ctx context.Context, row models.EInvoiceSubmission) (invoiceSnapshot, error) {
	var snap invoiceSnapshot
	payload, err := crypt.DecryptString(ctx, row.SnapshotEncrypted)
	if err != nil {
		return snap, err
	}
	err = json.Unmarshal([]byte(payload), &snap)
	return snap, err
}

func guestForFolio(ctx context.Context, propertyID, folioID int64) (models.Guest, error) {
	return db.SelectOne[models.Guest](ctx, `
        select g.* from folios f join stays s on s.id = f.stay_id and s.property_id = f.property_id
        join guests g on g.id = s.guest_id and g.property_id = s.property_id
        where f.property_id = ? and f.id = ?
    `, propertyID, folioID)
}
