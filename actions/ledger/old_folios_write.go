package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

// OldFolioPage returns the live migrated rows (or drafted pre-go-live nights) and catalogue options for the old-folio form.
func OldFolioPage(ctx context.Context, prop *models.Property, stayID int64) (OldFolioPageData, error) {
	goLive, inWindow, err := migrationWindow(ctx, prop)
	if err != nil {
		return OldFolioPageData{}, err
	}
	if !inWindow {
		return OldFolioPageData{}, ErrMigrationWindowClosed
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(ctx)
	if err != nil {
		return OldFolioPageData{}, err
	}
	rows, legacyNumber, openingBalance, err := loadOldFolioPageRows(ctx, prop, stay, goLive)
	if err != nil {
		return OldFolioPageData{}, err
	}
	items, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("active", true).OrderBy("name").Get(ctx)
	if err != nil {
		return OldFolioPageData{}, err
	}
	taxes, err := model.Query[models.Tax]().WhereEq("property_id", prop.ID).OrderBy("name").Get(ctx)
	if err != nil {
		return OldFolioPageData{}, err
	}
	return OldFolioPageData{
		StayID: stay.ID, Reference: stay.Reference, GoLiveDate: goLive.String(),
		LegacyNumber: legacyNumber, OpeningBalance: openingBalance, Rows: rows, ChargeItems: items, Taxes: taxes,
	}, nil
}

func loadOldFolioPageRows(ctx context.Context, prop *models.Property, stay models.Stay, goLive date.Date) ([]OldFolioRow, string, string, error) {
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and stay_id = ? and status <> 'voided'", prop.ID, stay.ID)
	if err != nil && !db.IsNotFound(err) {
		return nil, "", "", err
	}
	var legacyNumber string
	if folio.LegacyNumber != nil {
		legacyNumber = *folio.LegacyNumber
	}
	opening, _, err := OpeningBalanceFor(ctx, prop, stay.ID)
	if err != nil {
		return nil, "", "", err
	}
	if folio.ID != 0 {
		live, _, err := loadLiveOldFolioEntries(ctx, prop.ID, folio.ID)
		if err != nil {
			return nil, "", "", err
		}
		if len(live) > 0 {
			rows := make([]OldFolioRow, 0, len(live))
			for _, entry := range live {
				rows = append(rows, entry.row)
			}
			return rows, legacyNumber, opening.Amount, nil
		}
	}
	drafted, err := draftPreGoLiveNightRows(ctx, stay.ID, goLive)
	return drafted, legacyNumber, opening.Amount, err
}

func draftPreGoLiveNightRows(ctx context.Context, stayID int64, goLive date.Date) ([]OldFolioRow, error) {
	nights, err := db.Select[models.StayNight](ctx, `
		select * from stay_nights where stay_id = ? and date < ? order by date asc, id asc
	`, stayID, goLive)
	if err != nil {
		return nil, err
	}
	rows := make([]OldFolioRow, 0, len(nights))
	for _, n := range nights {
		rows = append(rows, OldFolioRow{
			Key:         fmt.Sprintf("night-%d", n.ID),
			Kind:        OldRowRoom,
			ServiceDate: n.Date.String(),
			Quantity:    1,
			Amount:      n.Amount.Round(2).String(),
		})
	}
	return rows, nil
}

func loadLiveOldFolioEntries(ctx context.Context, propertyID, folioID int64) (map[string]liveOldEntry, map[string]int, error) {
	lines, err := db.Select[models.FolioLine](ctx, `
		select * from folio_lines where folio_id = ? and migrated = true and reversal_of_id is null order by id asc
	`, folioID)
	if err != nil {
		return nil, nil, err
	}
	if len(lines) == 0 {
		return map[string]liveOldEntry{}, map[string]int{}, nil
	}
	lineIDs := make([]int64, len(lines))
	for i, l := range lines {
		lineIDs[i] = l.ID
	}
	reversed, err := reversedLineIDSet(ctx, lineIDs)
	if err != nil {
		return nil, nil, err
	}
	payments, refundedPayments, err := loadMigratedPayments(ctx, propertyID, lineIDs)
	if err != nil {
		return nil, nil, err
	}
	live := map[string]liveOldEntry{}
	versions := map[string]int{}
	for _, line := range lines {
		base, nextVer, ok := parseMigratedLineKey(folioID, line.IdempotencyKey)
		if !ok {
			continue
		}
		if nextVer > versions[base] {
			versions[base] = nextVer
		}
		if reversed[line.ID] {
			continue
		}
		var pay *models.Payment
		if p, ok := payments[line.ID]; ok {
			if refundedPayments[p.ID] {
				continue
			}
			pay = &p
		}
		live[base] = liveOldEntry{key: base, line: line, payment: pay, row: oldRowFromLine(line, pay, base)}
	}
	return live, versions, nil
}

func loadMigratedPayments(ctx context.Context, propertyID int64, lineIDs []int64) (map[int64]models.Payment, map[int64]bool, error) {
	rows, err := db.Select[models.Payment](ctx, "select * from payments where property_id = ? and folio_line_id = any(?) and refund_of_id is null", propertyID, lineIDs)
	if err != nil {
		return nil, nil, err
	}
	byLine := make(map[int64]models.Payment, len(rows))
	payIDs := make([]int64, 0, len(rows))
	for _, p := range rows {
		byLine[p.FolioLineID] = p
		payIDs = append(payIDs, p.ID)
	}
	refunded := map[int64]bool{}
	if len(payIDs) > 0 {
		ids, err := db.Select[int64](ctx, "select distinct refund_of_id from payments where property_id = ? and refund_of_id = any(?)", propertyID, payIDs)
		if err != nil {
			return nil, nil, err
		}
		for _, id := range ids {
			refunded[id] = true
		}
	}
	return byLine, refunded, nil
}

func applyOldFolioDiffTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, folio models.Folio, goLive date.Date, prepared []preparedOldRow, live map[string]liveOldEntry, versions map[string]int, numberChanged bool, newLegacy string) (SaveOldFolioResult, error) {
	submitted := make(map[string]bool, len(prepared))
	var toPost []preparedOldRow
	var toReplace []liveOldEntry
	for _, item := range prepared {
		submitted[item.row.Key] = true
		if old, exists := live[item.row.Key]; exists {
			if oldFolioRowsMatch(item, old) {
				continue
			}
			toReplace = append(toReplace, old)
		}
		toPost = append(toPost, item)
	}
	var toRemove []liveOldEntry
	for key, old := range live {
		if !submitted[key] {
			toRemove = append(toRemove, old)
		}
	}
	if len(toPost) == 0 && len(toRemove) == 0 && !numberChanged {
		return SaveOldFolioResult{Replayed: true}, nil
	}
	if numberChanged {
		if _, err := db.Exec(ctx, "update folios set legacy_number = nullif(?, ''), updated_at = now() where id = ?", newLegacy, folio.ID); err != nil {
			return SaveOldFolioResult{}, err
		}
	}
	openingReversed, err := reverseLiveOpeningBalancesTx(ctx, prop, actor, folio.ID, len(toPost) > 0)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	if err := writeOldFolioMutationsTx(ctx, prop, actor, stay.ID, folio.ID, toPost, toReplace, toRemove, versions); err != nil {
		return SaveOldFolioResult{}, err
	}
	added := len(toPost) - len(toReplace)
	if err := core.LogActivity(ctx, &prop.ID, actor, "folio.old_folio_saved", "folio", folio.ID, map[string]any{
		"added": added, "changed": len(toReplace), "removed": len(toRemove),
		"opening_balances_reversed": openingReversed, "go_live_date": goLive.String(),
	}); err != nil {
		return SaveOldFolioResult{}, err
	}
	return SaveOldFolioResult{AddedCount: added, ChangedCount: len(toReplace), RemovedCount: len(toRemove), OpeningBalancesReversed: openingReversed}, nil
}

func reverseLiveOpeningBalancesTx(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, hasNewLines bool) (int, error) {
	if !hasNewLines {
		return 0, nil
	}
	lines, err := db.Select[models.FolioLine](ctx, `
		select * from folio_lines l where l.folio_id = ? and l.source_type = ? and l.reversal_of_id is null
			and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id) order by l.id
	`, folioID, openingBalanceSource)
	if err != nil {
		return 0, err
	}
	for _, line := range lines {
		if _, err := writeLineReversals(ctx, prop, actor, folioID, line); err != nil {
			return 0, err
		}
	}
	return len(lines), nil
}

func reverseAllMigratedLinesTx(ctx context.Context, prop *models.Property, actor *models.User, folioID int64) (int, error) {
	live, _, err := loadLiveOldFolioEntries(ctx, prop.ID, folioID)
	if err != nil {
		return 0, err
	}
	for _, entry := range live {
		if err := undoOldFolioEntryTx(ctx, prop, actor, folioID, entry); err != nil {
			return 0, err
		}
	}
	return len(live), nil
}

func writeOldFolioMutationsTx(ctx context.Context, prop *models.Property, actor *models.User, stayID, folioID int64, toPost []preparedOldRow, toReplace, toRemove []liveOldEntry, versions map[string]int) error {
	keys := make([]string, len(toPost))
	for i, item := range toPost {
		keys[i] = oldFolioLineKey(folioID, item.row.Key, versions[item.row.Key])
	}
	// Order matches Estatell: non-payment lines, reversals, payment refunds, then new payments.
	for i, item := range toPost {
		if item.row.Kind == OldRowPayment {
			continue
		}
		if err := insertOldFolioLineTx(ctx, prop, actor, stayID, folioID, item, keys[i]); err != nil {
			return err
		}
	}
	undoList := append(append([]liveOldEntry{}, toReplace...), toRemove...)
	for _, entry := range undoList {
		if entry.payment == nil {
			if err := undoOldFolioEntryTx(ctx, prop, actor, folioID, entry); err != nil {
				return err
			}
		}
	}
	for _, entry := range undoList {
		if entry.payment != nil {
			if err := undoOldFolioEntryTx(ctx, prop, actor, folioID, entry); err != nil {
				return err
			}
		}
	}
	for i, item := range toPost {
		if item.row.Kind == OldRowPayment {
			if err := insertOldFolioPaymentTx(ctx, prop, actor, folioID, item, keys[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertOldFolioLineTx(ctx context.Context, prop *models.Property, actor *models.User, stayID, folioID int64, item preparedOldRow, key string) error {
	line := models.FolioLine{
		FolioID: folioID, ChargeItemID: item.row.ChargeItemID, TaxID: item.row.TaxID,
		Description: item.description, Quantity: item.row.Quantity, UnitAmount: item.unitAmount,
		Amount:      item.unitAmount.Mul(numeric.FromInt(int64(item.row.Quantity))).Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: item.serviceDate, Migrated: true,
		IdempotencyKey: key, UserID: actorID(actor),
	}
	if item.row.Kind == OldRowTax {
		line.Kind = models.TransactionTax
	} else {
		line.Kind = models.TransactionCharge
		if item.row.Kind == OldRowRoom {
			line.SourceType, line.SourceID = new("stay"), new(stayID)
		}
	}
	return model.Create(ctx, &line)
}

func insertOldFolioPaymentTx(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, item preparedOldRow, key string) error {
	line := models.FolioLine{
		FolioID: folioID, Kind: models.TransactionPayment,
		Description: "Paid in old system · " + item.description,
		Quantity:    1, UnitAmount: item.unitAmount, Amount: item.unitAmount.Neg().Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: item.serviceDate, Migrated: true,
		IdempotencyKey: key, UserID: actorID(actor),
	}
	if err := model.Create(ctx, &line); err != nil {
		return err
	}
	payment := models.Payment{
		PropertyID: prop.ID, FolioID: folioID, Method: models.PaymentOldSystem, Purpose: models.PurposeSettlement,
		Status: models.PaymentCompleted, Amount: item.unitAmount, Reference: new(item.description),
		ReceivedOn: item.serviceDate, FolioLineID: line.ID, ReceivedAt: date.Now(ctx), ReceivedBy: actorID(actor),
	}
	return model.Create(ctx, &payment)
}

func undoOldFolioEntryTx(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, entry liveOldEntry) error {
	if entry.payment == nil {
		_, err := reverseSingleLineTx(ctx, prop, actorID(actor), folioID, entry.line, nil, nil)
		return err
	}
	refundNo, err := core.NextFinancialDocumentNumber(ctx, prop, "refunds")
	if err != nil {
		return err
	}
	refundLine := models.FolioLine{
		FolioID: folioID, Kind: models.TransactionRefund,
		Description: "Refund old-system payment · " + entry.row.Description,
		Quantity:    1, UnitAmount: entry.payment.Amount, Amount: entry.payment.Amount.Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: entry.line.ServiceDate, Migrated: true,
		IdempotencyKey: fmt.Sprintf("migrated-refund:%d", entry.payment.ID), UserID: actorID(actor),
	}
	if err := model.Create(ctx, &refundLine); err != nil {
		return err
	}
	reason := "Old folio line changed or removed"
	refund := models.Payment{
		PropertyID: prop.ID, FolioID: folioID, Method: models.PaymentOldSystem, Purpose: entry.payment.Purpose,
		Status: models.PaymentCompleted, Amount: entry.payment.Amount, Reference: entry.payment.Reference,
		ReceivedOn: prop.BusinessDate, RefundOfID: new(entry.payment.ID), RefundNumber: &refundNo, RefundReason: &reason,
		FolioLineID: refundLine.ID, ReceivedAt: date.Now(ctx), ReceivedBy: actorID(actor),
	}
	return model.Create(ctx, &refund)
}
