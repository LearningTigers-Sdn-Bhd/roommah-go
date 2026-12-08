package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrNotATaxMove = errors.New("This line is not a tax moved from a guest folio.")

// guestCollectedTaxIDs returns the enabled collect-at-check-in taxes that post on the unit folio when a company pays the room charge.
func guestCollectedTaxIDs(ctx context.Context, prop *models.Property, stay models.Stay, chargeFolioID int64) (map[int64]bool, error) {
	chargeFolio, err := model.Query[models.Folio]().WhereEq("property_id", prop.ID).WhereEq("id", chargeFolioID).First(ctx)
	if err != nil {
		return nil, err
	}
	if chargeFolio.PayerCompanyID == nil || (chargeFolio.StayID != nil && *chargeFolio.StayID == stay.ID) {
		return nil, nil
	}
	guestPays, err := guestPaysCollectedTaxes(ctx, prop.ID, stay, *chargeFolio.PayerCompanyID)
	if err != nil || !guestPays {
		return nil, err
	}
	ids, err := db.Select[int64](ctx, "select id from taxes where property_id = ? and enabled = true and collect_at_check_in = true", prop.ID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func guestPaysCollectedTaxes(ctx context.Context, propertyID int64, stay models.Stay, companyID int64) (bool, error) {
	if stay.StayGroupID != nil {
		group, err := model.Query[models.StayGroup]().WhereEq("property_id", propertyID).WhereEq("id", *stay.StayGroupID).First(ctx)
		if err != nil {
			return false, err
		}
		if group.CollectedTaxesPayer != nil {
			return *group.CollectedTaxesPayer == models.CollectedTaxGuest, nil
		}
	}
	company, err := model.Query[models.Company]().WhereEq("property_id", propertyID).WhereEq("id", companyID).First(ctx)
	if err != nil {
		return false, err
	}
	return !company.PaysCollectedTaxes, nil
}

func resolveNightTaxFolioID(ctx context.Context, prop *models.Property, stay models.Stay, chargeFolioID int64, guestTaxIDs map[int64]bool, taxID int64, unitFolioID *int64) (int64, error) {
	if !guestTaxIDs[taxID] {
		return chargeFolioID, nil
	}
	if *unitFolioID == 0 {
		unitFolio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return 0, err
		}
		if unitFolio.Status != models.FolioOpen {
			return 0, ErrFolioNotOpen
		}
		*unitFolioID = unitFolio.ID
	}
	return *unitFolioID, nil
}

func validateCollectedTaxLines(ctx context.Context, folios map[int64]models.Folio, targetID int64, lines []models.FolioLine) error {
	if len(lines) == 0 {
		return nil
	}
	parentIDs := make([]int64, 0, len(lines))
	checkIDs := make([]int64, 0, len(lines)*2)
	for _, line := range lines {
		if line.Kind != models.TransactionTax || line.ReversalOfID != nil || line.ParentLineID == nil || line.FolioID == targetID {
			return ErrLineNotMovable
		}
		parentIDs = append(parentIDs, *line.ParentLineID)
		checkIDs = append(checkIDs, line.ID, *line.ParentLineID)
	}
	parents, err := loadLinesByID(ctx, parentIDs)
	if err != nil {
		return err
	}
	reversed, err := reversedLineIDSet(ctx, checkIDs)
	if err != nil {
		return err
	}
	for _, tax := range lines {
		parent, ok := parents[*tax.ParentLineID]
		if !ok || parent.ParentLineID != nil || parent.FolioID != targetID || reversed[tax.ID] || reversed[parent.ID] {
			return ErrLineNotMovable
		}
		if folios[tax.FolioID].Status != models.FolioOpen {
			return ErrFolioNotOpen
		}
	}
	return nil
}

func moveCollectedTaxesTx(ctx context.Context, prop *models.Property, actor *models.User, targetID int64, lines []models.FolioLine, token string) (numeric.Decimal, error) {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	total := numeric.FromInt(0).Round(2)
	for _, tax := range lines {
		copied := models.FolioLine{
			FolioID: targetID, ChargeItemID: tax.ChargeItemID, TaxID: tax.TaxID, Kind: tax.Kind,
			Description: tax.Description, Quantity: tax.Quantity, UnitAmount: tax.UnitAmount, Amount: tax.Amount,
			PostingDate: prop.BusinessDate, ServiceDate: tax.ServiceDate, SourceType: tax.SourceType, SourceID: tax.SourceID,
			ParentLineID: tax.ParentLineID, TransferGroupID: new(token),
			IdempotencyKey: fmt.Sprintf("transfer:%s:%d", token, tax.ID), UserID: userID,
		}
		if err := model.Create(ctx, &copied); err != nil {
			return total, err
		}
		if _, err := reverseSingleLineTx(ctx, prop, userID, tax.FolioID, tax, nil, new(token)); err != nil {
			return total, err
		}
		total = total.Add(tax.Amount)
	}
	return total, nil
}

// UndoCollectedTaxMove sends every live collected tax moved in the same transfer group back to its original guest folio under the same room line.
func UndoCollectedTaxMove(ctx context.Context, prop *models.Property, actor *models.User, groupID, folioID, lineID int64) (int, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		folios, err := lockGroupFolios(ctx, prop.ID, groupID)
		if err != nil {
			return 0, err
		}
		current, ok := folios[folioID]
		if !ok {
			return 0, sql.ErrNoRows
		}
		line, err := model.Query[models.FolioLine]().WhereEq("folio_id", current.ID).WhereEq("id", lineID).First(ctx)
		if err != nil {
			return 0, err
		}
		if line.TransferGroupID == nil {
			return 0, ErrNotATaxMove
		}
		return undoCollectedTaxMoveTx(ctx, prop, actor, groupID, folios, line)
	})
}

func undoCollectedTaxMoveTx(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, folios map[int64]models.Folio, current models.FolioLine) (int, error) {
	groupLines, err := db.Select[models.FolioLine](ctx, `
		select * from folio_lines where transfer_group_id = ? and folio_id = ? and reversal_of_id is null order by id
	`, *current.TransferGroupID, current.FolioID)
	if err != nil {
		return 0, err
	}
	originals, err := movedCollectedTaxOriginals(ctx, groupLines)
	if err != nil {
		return 0, err
	}
	if _, ok := originals[current.ID]; !ok {
		return 0, ErrNotATaxMove
	}
	copyIDs := make([]int64, 0, len(originals))
	for id := range originals {
		copyIDs = append(copyIDs, id)
	}
	reversed, err := reversedLineIDSet(ctx, copyIDs)
	if err != nil {
		return 0, err
	}
	if reversed[current.ID] {
		return 0, ErrAlreadyReversed
	}
	if folios[current.FolioID].Status != models.FolioOpen {
		return 0, ErrFolioNotOpen
	}
	liveCopies := make([]models.FolioLine, 0, len(originals))
	for _, l := range groupLines {
		orig, ok := originals[l.ID]
		if !ok || reversed[l.ID] {
			continue
		}
		if folios[orig.FolioID].Status != models.FolioOpen {
			return 0, ErrFolioNotOpen
		}
		liveCopies = append(liveCopies, l)
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return 0, err
	}
	return writeCollectedTaxUndoTx(ctx, prop, actor, groupID, current.FolioID, liveCopies, originals)
}

func writeCollectedTaxUndoTx(ctx context.Context, prop *models.Property, actor *models.User, groupID, folioID int64, copies []models.FolioLine, originals map[int64]models.FolioLine) (int, error) {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	undoToken := core.RandomHexToken(8)
	total := numeric.FromInt(0).Round(2)
	ids := make([]int64, 0, len(copies))
	for _, copyLine := range copies {
		orig := originals[copyLine.ID]
		if _, err := reverseSingleLineTx(ctx, prop, userID, copyLine.FolioID, copyLine, nil, new(undoToken)); err != nil {
			return 0, err
		}
		restored := models.FolioLine{
			FolioID: orig.FolioID, ChargeItemID: orig.ChargeItemID, TaxID: orig.TaxID, Kind: orig.Kind,
			Description: orig.Description, Quantity: orig.Quantity, UnitAmount: orig.UnitAmount, Amount: orig.Amount,
			PostingDate: prop.BusinessDate, ServiceDate: orig.ServiceDate, SourceType: orig.SourceType, SourceID: orig.SourceID,
			ParentLineID: orig.ParentLineID, TransferGroupID: new(undoToken),
			IdempotencyKey: fmt.Sprintf("transfer:%s:%d", undoToken, orig.ID), UserID: userID,
		}
		if err := model.Create(ctx, &restored); err != nil {
			return 0, err
		}
		total = total.Add(copyLine.Amount)
		ids = append(ids, copyLine.ID)
	}
	return len(copies), core.LogActivity(ctx, &prop.ID, actor, "folio.collected_tax_move_undone", "stay_group", groupID, map[string]any{
		"folio_id":          folioID,
		"folio_line_ids":    ids,
		"transfer_group_id": undoToken,
		"count":             len(copies),
		"amount":            total.Round(2).String(),
	})
}

// movedCollectedTaxOriginals maps each moved collected-tax copy ID to its original tax line on another folio under the same parent.
func movedCollectedTaxOriginals(ctx context.Context, lines []models.FolioLine) (map[int64]models.FolioLine, error) {
	origIDByCopy := map[int64]int64{}
	origIDs := make([]int64, 0)
	for _, l := range lines {
		if l.Kind != models.TransactionTax || l.ParentLineID == nil || l.ReversalOfID != nil || l.TransferGroupID == nil {
			continue
		}
		prefix := "transfer:" + *l.TransferGroupID + ":"
		if !strings.HasPrefix(l.IdempotencyKey, prefix) {
			continue
		}
		origID, err := strconv.ParseInt(strings.TrimPrefix(l.IdempotencyKey, prefix), 10, 64)
		if err != nil {
			continue
		}
		origIDByCopy[l.ID] = origID
		origIDs = append(origIDs, origID)
	}
	if len(origIDs) == 0 {
		return map[int64]models.FolioLine{}, nil
	}
	origMap, err := loadLinesByID(ctx, origIDs)
	if err != nil {
		return nil, err
	}
	found := map[int64]models.FolioLine{}
	for _, l := range lines {
		origID, ok := origIDByCopy[l.ID]
		if !ok {
			continue
		}
		orig, ok := origMap[origID]
		if ok && orig.Kind == models.TransactionTax && orig.ParentLineID != nil && *orig.ParentLineID == *l.ParentLineID && orig.FolioID != l.FolioID {
			found[l.ID] = orig
		}
	}
	return found, nil
}

func loadLinesByID(ctx context.Context, ids []int64) (map[int64]models.FolioLine, error) {
	rows, err := db.Select[models.FolioLine](ctx, "select * from folio_lines where id = any(?)", ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]models.FolioLine, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, nil
}

func reversedLineIDSet(ctx context.Context, ids []int64) (map[int64]bool, error) {
	rows, err := db.Select[int64](ctx, "select reversal_of_id from folio_lines where reversal_of_id = any(?)", ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(rows))
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}
