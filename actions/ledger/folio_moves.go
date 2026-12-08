package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const maxMovedCharges = 200

var (
	ErrNothingToMove      = errors.New("Tick at least one charge or choose a scheduled stay to move.")
	ErrTooManyCharges     = errors.New("Move at most 200 charges at a time. Move the rest in a second step.")
	ErrLineNotMovable     = errors.New("One of these charges cannot move: it is a tax, a payment, a reversal or already moved.")
	ErrMoveTargetNotGroup = errors.New("Choose an open folio of this reservation as the target.")
)

// MoveGroupCharges reverses each charge (with its live children) on its folio, posts a copy on the target, and saves any scheduled routing choices in one transaction.
func MoveGroupCharges(ctx context.Context, prop *models.Property, actor *models.User, groupID, targetID int64, lineIDs []int64, schedules []MoveScheduleChoice) (MoveGroupChargesResult, error) {
	lineIDs = dedupeInt64s(lineIDs)
	schedules = dedupeSchedules(schedules)
	if len(lineIDs) == 0 && len(schedules) == 0 {
		return MoveGroupChargesResult{}, ErrNothingToMove
	}
	if len(lineIDs) > maxMovedCharges {
		return MoveGroupChargesResult{}, ErrTooManyCharges
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (MoveGroupChargesResult, error) {
		return moveGroupChargesTx(ctx, prop, actor, groupID, targetID, lineIDs, schedules)
	})
}

func moveGroupChargesTx(ctx context.Context, prop *models.Property, actor *models.User, groupID, targetID int64, lineIDs []int64, schedules []MoveScheduleChoice) (MoveGroupChargesResult, error) {
	folios, err := lockGroupFolios(ctx, prop.ID, groupID)
	if err != nil {
		return MoveGroupChargesResult{}, err
	}
	if target, ok := folios[targetID]; !ok || target.Status != models.FolioOpen {
		return MoveGroupChargesResult{}, ErrMoveTargetNotGroup
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return MoveGroupChargesResult{}, err
	}
	if err := validateMoveSchedules(ctx, prop, groupID, schedules); err != nil {
		return MoveGroupChargesResult{}, err
	}
	lines, err := loadMovableLines(ctx, folios, targetID, lineIDs)
	if err != nil {
		return MoveGroupChargesResult{}, err
	}
	total, sourceIDs, err := moveSelectedLines(ctx, prop, actor, targetID, lines)
	if err != nil {
		return MoveGroupChargesResult{}, err
	}
	created, replaced, err := saveMoveScheduleRules(ctx, groupID, targetID, schedules)
	if err != nil {
		return MoveGroupChargesResult{}, err
	}
	if err := logGroupChargesMoved(ctx, prop, actor, groupID, targetID, lineIDs, len(lines), total, schedules, created, replaced); err != nil {
		return MoveGroupChargesResult{}, err
	}
	if err := closeSettledUnitFoliosTx(ctx, prop, actor, folios, sourceIDs); err != nil {
		return MoveGroupChargesResult{}, err
	}
	return MoveGroupChargesResult{ChargeCount: len(lines), ScheduleCount: len(schedules), Amount: total}, nil
}

func loadMovableLines(ctx context.Context, folios map[int64]models.Folio, targetID int64, lineIDs []int64) ([]models.FolioLine, error) {
	if len(lineIDs) == 0 {
		return nil, nil
	}
	return movableLines(ctx, folios, targetID, lineIDs)
}

func moveSelectedLines(ctx context.Context, prop *models.Property, actor *models.User, targetID int64, lines []models.FolioLine) (numeric.Decimal, map[int64]bool, error) {
	total := numeric.FromInt(0).Round(2)
	sourceIDs := map[int64]bool{}
	if len(lines) == 0 {
		return total, sourceIDs, nil
	}
	total, err := transferLines(ctx, prop, actor, targetID, lines, core.RandomHexToken(8))
	if err != nil {
		return total, nil, err
	}
	for _, line := range lines {
		sourceIDs[line.FolioID] = true
	}
	return total, sourceIDs, nil
}

func logGroupChargesMoved(ctx context.Context, prop *models.Property, actor *models.User, groupID, targetID int64, lineIDs []int64, count int, total numeric.Decimal, schedules []MoveScheduleChoice, created, replaced []scheduleRuleChange) error {
	return core.LogActivity(ctx, &prop.ID, actor, "folio.charges_moved", "stay_group", groupID, map[string]any{
		"count":           count,
		"amount":          total.String(),
		"target_folio_id": targetID,
		"line_ids":        lineIDs,
		"schedules":       schedules,
		"rules_created":   created,
		"rules_replaced":  replaced,
	})
}

func dedupeInt64s(in []int64) []int64 {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(in))
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func lockGroupFolios(ctx context.Context, propertyID, groupID int64) (map[int64]models.Folio, error) {
	if _, err := LockStayGroup(ctx, propertyID, groupID); err != nil {
		return nil, err
	}
	rows, err := db.Select[models.Folio](ctx, `
		select f.* from folios f where f.property_id = ? and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or exists(
			select 1 from stays s where s.id = f.stay_id and s.property_id = f.property_id and s.stay_group_id = ?))
		order by f.id for update
	`, propertyID, groupID, groupID, groupID)
	folios := make(map[int64]models.Folio, len(rows))
	for _, folio := range rows {
		folios[folio.ID] = folio
	}
	return folios, err
}

func movableLines(ctx context.Context, folios map[int64]models.Folio, targetID int64, ids []int64) ([]models.FolioLine, error) {
	folioIDs := make([]int64, 0, len(folios))
	for id := range folios {
		folioIDs = append(folioIDs, id)
	}
	lines, err := db.Select[models.FolioLine](ctx, "select * from folio_lines where id = any(?) and folio_id = any(?) order by id", ids, folioIDs)
	if err != nil {
		return nil, err
	}
	if len(lines) != len(ids) {
		return nil, sql.ErrNoRows
	}
	for _, line := range lines {
		if err := checkLineMovable(ctx, line); err != nil {
			return nil, err
		}
		if line.FolioID == targetID || folios[line.FolioID].Status != models.FolioOpen {
			return nil, ErrLineNotMovable
		}
	}
	return lines, nil
}

func checkLineMovable(ctx context.Context, line models.FolioLine) error {
	if line.Kind != models.TransactionCharge || line.ParentLineID != nil || line.ReversalOfID != nil {
		return ErrLineNotMovable
	}
	reversed, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where reversal_of_id = ?)", line.ID)
	if err == nil && reversed {
		return ErrLineNotMovable
	}
	return err
}

func transferLines(ctx context.Context, prop *models.Property, actor *models.User, targetID int64, lines []models.FolioLine, token string) (numeric.Decimal, error) {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	total := numeric.FromInt(0).Round(2)
	for _, line := range lines {
		// Copy before reversing: the copy takes only children that are still live.
		if err := copyLineTree(ctx, prop, userID, targetID, line, nil, token); err != nil {
			return total, err
		}
		if _, err := reverseLineTree(ctx, prop, userID, line.FolioID, line, nil); err != nil {
			return total, err
		}
		total = total.Add(line.Amount)
	}
	return total, nil
}

// copyLineTree posts a copy of a line and its live children on another folio; the source and service date stay.
func copyLineTree(ctx context.Context, prop *models.Property, userID *int64, folioID int64, line models.FolioLine, parentID *int64, token string) error {
	copied := models.FolioLine{FolioID: folioID, ChargeItemID: line.ChargeItemID, TaxID: line.TaxID, Kind: line.Kind,
		Description: line.Description, Quantity: line.Quantity, UnitAmount: line.UnitAmount, Amount: line.Amount,
		PostingDate: prop.BusinessDate, ServiceDate: line.ServiceDate, SourceType: line.SourceType, SourceID: line.SourceID,
		ParentLineID: parentID, IdempotencyKey: fmt.Sprintf("transfer:%s:%d", token, line.ID), UserID: userID}
	if err := model.Create(ctx, &copied); err != nil {
		return err
	}
	children, err := db.Select[models.FolioLine](ctx, `select * from folio_lines c where c.parent_line_id = ? and c.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.reversal_of_id = c.id) order by c.id`, line.ID)
	if err != nil {
		return err
	}
	for _, child := range children {
		if err := copyLineTree(ctx, prop, userID, folioID, child, new(copied.ID), token); err != nil {
			return err
		}
	}
	return nil
}
