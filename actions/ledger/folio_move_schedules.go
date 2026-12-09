package ledger

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/events"
	"app/models"
)

type MoveScheduleScope string

const (
	MoveScopeRoom MoveScheduleScope = "room"
	MoveScopeAll  MoveScheduleScope = "all"
)

func (s MoveScheduleScope) Valid() bool {
	return s == MoveScopeRoom || s == MoveScopeAll
}

type MoveScheduleChoice struct {
	StayID int64             `json:"stay_id"`
	Scope  MoveScheduleScope `json:"scope"`
}

type MoveGroupChargesResult struct {
	ChargeCount   int
	ScheduleCount int
	Amount        numeric.Decimal
}

type GroupScheduledStay struct {
	StayID      int64           `json:"stay_id"`
	Reference   string          `json:"reference"`
	UnitName    string          `json:"unit_name"`
	NightsCount int             `json:"nights_count"`
	RoomTotal   numeric.Decimal `json:"room_total"`
}

type scheduleRuleChange struct {
	StayID        int64                       `json:"stay_id"`
	Category      *models.TransactionCategory `json:"category"`
	TargetFolioID int64                       `json:"target_folio_id"`
}

var (
	ErrNothingScheduled    = errors.New("This unit has no scheduled nights left to move.")
	ErrInvalidMoveSchedule = errors.New("Choose room nights or all charges for each scheduled stay.")
)

// GroupScheduledMoveOptions lists group stays that still have unposted nights from the business date onward.
func GroupScheduledMoveOptions(ctx context.Context, prop *models.Property, groupID int64) ([]GroupScheduledStay, error) {
	return db.Select[GroupScheduledStay](ctx, `
		select s.id as stay_id, s.reference,
			coalesce(u.name, ut.name, '') as unit_name,
			count(sn.id)::int as nights_count,
			coalesce(sum(sn.amount), 0)::numeric(12,2) as room_total
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		left join units u on u.id = s.unit_id
		left join unit_types ut on ut.id = s.unit_type_id
		where s.property_id = ? and s.stay_group_id = ?
			and s.status not in ('cancelled', 'no_show')
			and sn.date >= ?
			and not (sn.date = ? and s.status = 'checked_out')
			and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
		group by s.id, s.reference, u.name, ut.name
		order by s.id
	`, prop.ID, groupID, prop.BusinessDate, prop.BusinessDate)
}

func dedupeSchedules(in []MoveScheduleChoice) []MoveScheduleChoice {
	seen := make(map[int64]int, len(in))
	out := make([]MoveScheduleChoice, 0, len(in))
	for _, choice := range in {
		if idx, ok := seen[choice.StayID]; ok {
			out[idx] = choice
			continue
		}
		seen[choice.StayID] = len(out)
		out = append(out, choice)
	}
	return out
}

func validateMoveSchedules(ctx context.Context, prop *models.Property, groupID int64, schedules []MoveScheduleChoice) error {
	if len(schedules) == 0 {
		return nil
	}
	ids := make([]int64, len(schedules))
	for i, s := range schedules {
		if !s.Scope.Valid() {
			return ErrInvalidMoveSchedule
		}
		ids[i] = s.StayID
	}
	stays, err := db.Select[models.Stay](ctx, `
		select * from stays where property_id = ? and stay_group_id = ? and id = any(?) order by id
	`, prop.ID, groupID, ids)
	if err != nil {
		return err
	}
	if len(stays) != len(ids) {
		return sql.ErrNoRows
	}
	eligibleIDs, err := stayIDsWithNightsToCharge(ctx, prop.BusinessDate, ids)
	if err != nil {
		return err
	}
	for _, stay := range stays {
		if stay.Status == models.StayCancelled || stay.Status == models.StayNoShow || !eligibleIDs[stay.ID] {
			return ErrNothingScheduled
		}
	}
	return nil
}

func stayIDsWithNightsToCharge(ctx context.Context, businessDate date.Date, stayIDs []int64) (map[int64]bool, error) {
	rows, err := db.Select[int64](ctx, `
		select distinct sn.stay_id
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		where sn.stay_id = any(?)
			and sn.date >= ?
			and not (sn.date = ? and s.status = 'checked_out')
			and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
	`, stayIDs, businessDate, businessDate)
	if err != nil {
		return nil, err
	}
	eligible := make(map[int64]bool, len(rows))
	for _, id := range rows {
		eligible[id] = true
	}
	return eligible, nil
}

func saveMoveScheduleRules(ctx context.Context, groupID, targetID int64, schedules []MoveScheduleChoice) ([]scheduleRuleChange, []scheduleRuleChange, error) {
	var created, replaced []scheduleRuleChange
	for _, choice := range schedules {
		categories := []*models.TransactionCategory{new(models.CatUnit)}
		if choice.Scope == MoveScopeAll {
			categories = append(categories, nil)
		}
		for _, category := range categories {
			c, r, err := upsertMoveManualRule(ctx, groupID, choice.StayID, category, targetID)
			if err != nil {
				return nil, nil, err
			}
			if r != nil {
				replaced = append(replaced, *r)
			}
			if c != nil {
				created = append(created, *c)
			}
		}
	}
	return created, replaced, nil
}

func upsertMoveManualRule(ctx context.Context, groupID, stayID int64, category *models.TransactionCategory, targetID int64) (*scheduleRuleChange, *scheduleRuleChange, error) {
	existing, err := db.SelectOne[models.FolioRoutingRule](ctx, `
		select * from folio_routing_rules
		where stay_group_id = ? and stay_id = ? and category is not distinct from ? and transaction_code_id is null and source = 'manual'
	`, groupID, stayID, category)
	if err != nil && !db.IsNotFound(err) {
		return nil, nil, err
	}
	var replaced *scheduleRuleChange
	if err == nil {
		if existing.TargetFolioID == targetID {
			return nil, nil, nil
		}
		replaced = &scheduleRuleChange{StayID: stayID, Category: existing.Category, TargetFolioID: existing.TargetFolioID}
		if _, err := db.Exec(ctx, "delete from folio_routing_rules where id = ?", existing.ID); err != nil {
			return nil, nil, err
		}
	}
	rule := models.FolioRoutingRule{
		StayGroupID:   groupID,
		StayID:        new(stayID),
		Category:      category,
		TargetFolioID: targetID,
		Source:        models.RoutingManual,
	}
	if err := model.Create(ctx, &rule); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, replaced, nil
		}
		return nil, nil, err
	}
	return &scheduleRuleChange{StayID: stayID, Category: category, TargetFolioID: targetID}, replaced, nil
}

func closeSettledUnitFoliosTx(ctx context.Context, prop *models.Property, actor *models.User, folios map[int64]models.Folio, sourceIDs map[int64]bool) error {
	if actor == nil {
		return nil
	}
	for id := range sourceIDs {
		folio, ok := folios[id]
		if !ok || folio.Status != models.FolioOpen || folio.StayID == nil {
			continue
		}
		if err := closeSettledUnitFolioTx(ctx, prop, actor, folio); err != nil {
			return err
		}
	}
	return nil
}

func closeSettledUnitFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio) error {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", *folio.StayID).First(ctx)
	if err != nil || stay.Status != models.StayCheckedOut {
		return err
	}
	hasPending, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from gateway_refund_allocations r
			join payments p on p.id = r.payment_id and p.property_id = r.property_id
			where p.folio_id = ? and r.status = 'pending')
	`, folio.ID)
	if err != nil || hasPending {
		return err
	}
	balance, err := FolioBalance(ctx, folio.ID)
	if err != nil || !balance.IsZero() {
		return err
	}
	if folio.InvoiceNumber == nil {
		inv, err := core.NextFinancialDocumentNumber(ctx, prop, "invoices")
		if err != nil {
			return err
		}
		folio.InvoiceNumber = &inv
	}
	now := date.Now(ctx)
	folio.Status, folio.ClosedAt, folio.ClosedBy = models.FolioClosed, &now, new(actor.ID)
	if err := model.Save(ctx, &folio); err != nil {
		return err
	}
	if err := core.LogActivity(ctx, new(prop.ID), actor, "folio.closed", "folio", folio.ID, map[string]any{
		"number":         folio.Number,
		"invoice_number": folio.InvoiceNumber,
	}); err != nil {
		return err
	}
	if err := recordFolioClosedWebhook(ctx, prop, folio); err != nil {
		return err
	}
	stayID := *folio.StayID
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return event.Dispatch(ctx, events.FolioClosed{PropertyID: prop.ID, StayID: stayID})
	})
}
