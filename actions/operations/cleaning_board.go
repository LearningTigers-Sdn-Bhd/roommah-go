package operations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type CleaningSummary struct {
	Pending    int `json:"pending"`
	InProgress int `json:"inProgress"`
	Clean      int `json:"clean"`
	Inspected  int `json:"inspected"`
	Blocked    int `json:"blocked"`
	MyCount    int `json:"myCount"`
}

type CleaningStaffOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CleaningUnitOption struct {
	ID           int64  `json:"id" db:"id"`
	Name         string `json:"name" db:"name"`
	DoNotDisturb bool   `json:"doNotDisturb" db:"do_not_disturb"`
}

type CleaningTaskRow struct {
	ID               int64               `json:"id"`
	UnitID           int64               `json:"unitId"`
	UnitName         string              `json:"unitName"`
	UnitTypeName     string              `json:"unitTypeName"`
	ScheduledDate    string              `json:"scheduledDate"`
	TriggerLabel     string              `json:"triggerLabel"`
	StayReference    *string             `json:"stayReference"`
	NextArrival      *string             `json:"nextArrival"`
	Status           models.Badge        `json:"status"`
	AllowedMoves     []models.EnumOption `json:"allowedMoves"`
	IsPriority       bool                `json:"isPriority"`
	DoNotDisturb     bool                `json:"doNotDisturb"`
	NeedsMaintenance bool                `json:"needsMaintenance"`
	IsBlocked        bool                `json:"isBlocked"`
	AssignedTo       *int64              `json:"assignedTo"`
	AssigneeName     *string             `json:"assigneeName"`
	StartedAt        *string             `json:"startedAt"`
	FinishedAt       *string             `json:"finishedAt"`
	Remark           *string             `json:"remark"`
	StartURL         string              `json:"startUrl"`
	StatusURL        string              `json:"statusUrl"`
	AssignmentURL    string              `json:"assignmentUrl"`
	NotesURL         string              `json:"notesUrl"`
}

type CleaningBoardData struct {
	BusinessDate string                `json:"businessDate"`
	MineOnly     bool                  `json:"mineOnly"`
	Summary      CleaningSummary       `json:"summary"`
	Tasks        []CleaningTaskRow     `json:"tasks"`
	DormUnits    []CleaningDormUnitRow `json:"dormUnits"`
	Cleaners     []CleaningStaffOption `json:"cleaners"`
	Units        []CleaningUnitOption  `json:"units"`
}

type cleaningBoardDBRow struct {
	ID               int64                        `db:"id"`
	UnitID           int64                        `db:"unit_id"`
	UnitName         string                       `db:"unit_name"`
	UnitTypeName     string                       `db:"unit_type_name"`
	ScheduledDate    date.Date                    `db:"scheduled_date"`
	TriggerSource    models.CleaningTriggerSource `db:"trigger_source"`
	StayReference    *string                      `db:"stay_reference"`
	NextArrival      *date.Date                   `db:"next_arrival"`
	Status           models.CleaningTaskStatus    `db:"status"`
	IsPriority       bool                         `db:"is_priority"`
	DoNotDisturb     bool                         `db:"do_not_disturb"`
	NeedsMaintenance bool                         `db:"needs_maintenance"`
	IsBlocked        bool                         `db:"is_blocked"`
	AssignedTo       *int64                       `db:"assigned_to"`
	AssigneeName     *string                      `db:"assignee_name"`
	StartedAt        *time.Time                   `db:"started_at"`
	FinishedAt       *time.Time                   `db:"finished_at"`
	Remark           *string                      `db:"remark"`
}

func BuildCleaningBoard(ctx context.Context, prop *models.Property, actor *models.User, mineOnly, canUpdate, canInspect bool) (CleaningBoardData, error) {
	rows, err := queryCleaningBoardRows(ctx, prop.ID, prop.BusinessDate)
	if err != nil {
		return CleaningBoardData{}, err
	}
	cleaners, err := loadPropertyCleaners(ctx, prop.ID)
	if err != nil {
		return CleaningBoardData{}, err
	}
	units, err := db.Select[CleaningUnitOption](ctx, `
		select id, name, coalesce(do_not_disturb_on = ?, false) as do_not_disturb
		from units where property_id = ? and archived_at is null
		order by position, name, id
	`, prop.BusinessDate, prop.ID)
	if err != nil {
		return CleaningBoardData{}, err
	}
	dormUnits, err := loadCleaningDormUnits(ctx, prop, canUpdate, canInspect)
	if err != nil {
		return CleaningBoardData{}, err
	}

	var summary CleaningSummary
	tasks := make([]CleaningTaskRow, 0, len(rows))
	for _, r := range rows {
		tallyCleaningSummary(&summary, r, actor)
		if mineOnly && (actor == nil || r.AssignedTo == nil || *r.AssignedTo != actor.ID) {
			continue
		}
		tasks = append(tasks, mapCleaningTaskRow(prop.Code, r, canUpdate, canInspect))
	}

	return CleaningBoardData{
		BusinessDate: prop.BusinessDate.String(),
		MineOnly:     mineOnly,
		Summary:      summary,
		Tasks:        tasks,
		DormUnits:    dormUnits,
		Cleaners:     cleaners,
		Units:        units,
	}, nil
}

func queryCleaningBoardRows(ctx context.Context, propertyID int64, biz date.Date) ([]cleaningBoardDBRow, error) {
	return db.Select[cleaningBoardDBRow](ctx, `
		select
			ct.id, ct.unit_id, u.name as unit_name, ut.name as unit_type_name,
			ct.scheduled_date, ct.trigger_source, s.reference as stay_reference,
			(
				select min(ns.arrival_date) from stays ns
				where ns.property_id = ct.property_id and ns.unit_id = ct.unit_id
				  and ns.status = 'confirmed' and ns.arrival_date >= ?
			) as next_arrival,
			ct.status, ct.is_priority, ct.needs_maintenance,
			coalesce(u.do_not_disturb_on = ?, false) as do_not_disturb,
			exists(
				select 1 from unit_blocks ub
				where ub.property_id = ct.property_id and ub.unit_id = ct.unit_id
				  and ub.completed_at is null and ub.starts_on <= ? and ub.ends_on >= ?
			) as is_blocked,
			ct.assigned_to, assignee.name as assignee_name,
			ct.started_at, ct.finished_at, ct.remark
		from cleaning_tasks ct
		join units u on u.id = ct.unit_id and u.property_id = ct.property_id
		join unit_types ut on ut.id = u.unit_type_id
		left join stays s on s.id = ct.stay_id
		left join users assignee on assignee.id = ct.assigned_to
		where ct.property_id = ?
		  and u.archived_at is null
		  and (ct.scheduled_date = ? or ct.status in ('pending', 'in_progress'))
		order by ct.is_priority desc, ct.scheduled_date asc, u.position asc, u.name asc, ct.id asc
	`, biz, biz, biz, biz, propertyID, biz)
}

func loadPropertyCleaners(ctx context.Context, propertyID int64) ([]CleaningStaffOption, error) {
	return db.Select[CleaningStaffOption](ctx, `
		select distinct u.id, u.name
		from property_memberships pm
		join users u on u.id = pm.user_id
		join roles r on r.id = pm.role_id
		left join role_permissions rp on rp.role_id = r.id and rp.permission = ?
		where pm.property_id = ?
		  and pm.deactivated_at is null
		  and u.deactivated_at is null
		  and (r.default_role = 'owner' or rp.permission is not null)
		order by u.name asc
	`, string(models.PermCleaningUpdate), propertyID)
}

func tallyCleaningSummary(s *CleaningSummary, r cleaningBoardDBRow, actor *models.User) {
	if actor != nil && r.AssignedTo != nil && *r.AssignedTo == actor.ID {
		s.MyCount++
	}
	if r.IsBlocked {
		s.Blocked++
		return
	}
	switch r.Status {
	case models.CleaningPending:
		s.Pending++
	case models.CleaningInProgress:
		s.InProgress++
	case models.CleaningClean:
		s.Clean++
	case models.CleaningInspected:
		s.Inspected++
	}
}

func mapCleaningTaskRow(code string, r cleaningBoardDBRow, canUpdate, canInspect bool) CleaningTaskRow {
	var nextArr *string
	if r.NextArrival != nil {
		s := r.NextArrival.String()
		nextArr = &s
	}
	var started, finished *string
	if r.StartedAt != nil {
		s := r.StartedAt.Format("15:04")
		started = &s
	}
	if r.FinishedAt != nil {
		s := r.FinishedAt.Format("15:04")
		finished = &s
	}

	base := fmt.Sprintf("/p/%s/cleaning/tasks/%d", code, r.ID)
	return CleaningTaskRow{
		ID: r.ID, UnitID: r.UnitID, UnitName: r.UnitName, UnitTypeName: r.UnitTypeName,
		ScheduledDate: r.ScheduledDate.String(), TriggerLabel: r.TriggerSource.Label(),
		StayReference: r.StayReference, NextArrival: nextArr,
		Status: r.Status.Badge(), AllowedMoves: allowedCleaningMoves(r.Status, r.IsBlocked, canUpdate, canInspect),
		IsPriority: r.IsPriority, DoNotDisturb: r.DoNotDisturb, NeedsMaintenance: r.NeedsMaintenance, IsBlocked: r.IsBlocked,
		AssignedTo: r.AssignedTo, AssigneeName: r.AssigneeName,
		StartedAt: started, FinishedAt: finished, Remark: r.Remark,
		StartURL: base + "/start", StatusURL: base + "/status",
		AssignmentURL: base + "/assignment", NotesURL: base + "/notes",
	}
}

func allowedCleaningMoves(cur models.CleaningTaskStatus, blocked, canUpdate, canInspect bool) []models.EnumOption {
	if blocked || !canUpdate {
		return []models.EnumOption{}
	}
	candidates := []models.CleaningTaskStatus{models.CleaningClean, models.CleaningInspected, models.CleaningPending}
	out := make([]models.EnumOption, 0, len(candidates))
	for _, next := range candidates {
		if next == cur || !cur.CanTransitionTo(next) {
			continue
		}
		if next == models.CleaningInspected && !canInspect {
			continue
		}
		out = append(out, models.EnumOption{Value: string(next), Label: next.Label()})
	}
	return out
}
