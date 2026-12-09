package housekeeping

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrCleaningTransitionInvalid = errors.New("cannot move this cleaning task to the requested status")
	ErrUnitBlockedForCleaning    = errors.New("this unit is blocked and cannot change cleaning status")
	ErrInspectPermissionRequired = errors.New("you need cleaning.inspect permission to mark a unit inspected")
	ErrAssigneeNotInProperty     = errors.New("the selected cleaner does not belong to this property")
	ErrCleaningAlreadyStarted    = errors.New("this cleaning task is already in progress")
)

type ManualCleaningTaskInput struct {
	UnitID     int64
	AssignedTo *int64
	IsPriority bool
	Remark     *string
}

func CreateTurnoverTaskFromCheckout(ctx context.Context, prop *models.Property, stay models.Stay) error {
	if stay.BedID != nil {
		return createBedTurnoverTaskFromCheckout(ctx, prop, stay)
	}
	if stay.UnitID == nil {
		return nil
	}
	unitID := *stay.UnitID
	if _, err := db.Exec(ctx, "update units set housekeeping_status = 'dirty', updated_at = now() where id = ? and property_id = ?", unitID, prop.ID); err != nil {
		return err
	}

	sameDayArrival, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stays
			where property_id = ? and unit_id = ? and id <> ?
			  and arrival_date = ? and status = 'confirmed'
		)
	`, prop.ID, unitID, stay.ID, prop.BusinessDate)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("checkout:%d", stay.ID)
	_, err = db.Exec(ctx, `
		insert into cleaning_tasks (
			property_id, unit_id, stay_id, scheduled_date, trigger_source,
			status, is_priority, idempotency_key, created_at, updated_at
		) values (?, ?, ?, ?, 'departure', 'pending', ?, ?, now(), now())
		on conflict (property_id, idempotency_key) where idempotency_key is not null do nothing
	`, prop.ID, unitID, stay.ID, prop.BusinessDate, sameDayArrival, key)
	return err
}

func createBedTurnoverTaskFromCheckout(ctx context.Context, prop *models.Property, stay models.Stay) error {
	bed, err := db.SelectOne[models.Bed](ctx, `
		select b.* from beds b join units u on u.id = b.unit_id
		where b.id = ? and u.property_id = ?
	`, *stay.BedID, prop.ID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, "update beds set housekeeping_status = 'dirty', status_changed_at = ?, updated_at = ? where id = ?", now, now, bed.ID); err != nil {
		return err
	}
	if err := SyncDormUnitStatusTx(ctx, prop.ID, bed.UnitID); err != nil {
		return err
	}
	sameDayArrival, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stays
			where property_id = ? and bed_id = ? and id <> ?
			  and arrival_date = ? and status = 'confirmed'
		)
	`, prop.ID, bed.ID, stay.ID, prop.BusinessDate)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("checkout:%d", stay.ID)
	_, err = db.Exec(ctx, `
		insert into cleaning_tasks (
			property_id, unit_id, stay_id, scheduled_date, trigger_source,
			status, is_priority, idempotency_key, created_at, updated_at
		) values (?, ?, ?, ?, 'departure', 'pending', ?, ?, now(), now())
		on conflict (property_id, idempotency_key) where idempotency_key is not null do nothing
	`, prop.ID, bed.UnitID, stay.ID, prop.BusinessDate, sameDayArrival, key)
	return err
}

func CreateTurnoverTaskFromAudit(ctx context.Context, propertyID, unitID int64, stayID *int64, scheduledDate date.Date) error {
	sameDayArrival, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stays
			where property_id = ? and unit_id = ?
			  and arrival_date = ? and status = 'confirmed'
		)
	`, propertyID, unitID, scheduledDate)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("audit:%d:%s", unitID, scheduledDate.String())
	_, err = db.Exec(ctx, `
		insert into cleaning_tasks (
			property_id, unit_id, stay_id, scheduled_date, trigger_source,
			status, is_priority, idempotency_key, created_at, updated_at
		) values (?, ?, ?, ?, 'night_audit', 'pending', ?, ?, now(), now())
		on conflict (property_id, idempotency_key) where idempotency_key is not null do nothing
	`, propertyID, unitID, stayID, scheduledDate, sameDayArrival, key)
	return err
}

func CreateManualCleaningTask(ctx context.Context, prop *models.Property, actor *models.User, input ManualCleaningTaskInput) (models.CleaningTask, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.CleaningTask, error) {
		unit, err := model.Query[models.Unit]().WhereEq("id", input.UnitID).WhereEq("property_id", prop.ID).WhereNull("archived_at").First(ctx)
		if err != nil {
			return models.CleaningTask{}, err
		}
		if input.AssignedTo != nil {
			if err := ensureActivePropertyMember(ctx, prop.ID, *input.AssignedTo); err != nil {
				return models.CleaningTask{}, err
			}
		}

		task := models.CleaningTask{
			PropertyID: prop.ID, UnitID: unit.ID, ScheduledDate: prop.BusinessDate,
			TriggerSource: models.TriggerManual, Status: models.CleaningPending,
			IsPriority: input.IsPriority, AssignedTo: input.AssignedTo, Remark: core.TrimOptional(input.Remark),
		}
		if err := model.Create(ctx, &task); err != nil {
			return models.CleaningTask{}, err
		}
		if _, err := db.Exec(ctx, "update units set housekeeping_status = 'dirty', updated_at = now() where id = ? and property_id = ?", unit.ID, prop.ID); err != nil {
			return models.CleaningTask{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "cleaning_task.created", "cleaning_task", task.ID, map[string]any{
			"unit_id": unit.ID, "trigger": task.TriggerSource,
		})
		return task, err
	})
}

func StartCleaningTask(ctx context.Context, prop *models.Property, actor *models.User, taskID int64) (models.CleaningTask, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.CleaningTask, error) {
		task, err := lockCleaningTask(ctx, prop.ID, taskID)
		if err != nil {
			return models.CleaningTask{}, err
		}
		if blocked, err := isUnitBlockedOnDate(ctx, prop.ID, task.UnitID, prop.BusinessDate); err != nil || blocked {
			if err != nil {
				return models.CleaningTask{}, err
			}
			return models.CleaningTask{}, ErrUnitBlockedForCleaning
		}
		if task.Status == models.CleaningInProgress {
			return models.CleaningTask{}, ErrCleaningAlreadyStarted
		}
		if !task.Status.CanTransitionTo(models.CleaningInProgress) {
			return models.CleaningTask{}, ErrCleaningTransitionInvalid
		}

		now := date.Now(ctx)
		task.Status = models.CleaningInProgress
		task.StartedAt = &now
		if task.AssignedTo == nil && actor != nil {
			task.AssignedTo = new(actor.ID)
		}
		if err := model.Save(ctx, &task); err != nil {
			return models.CleaningTask{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "cleaning_task.started", "cleaning_task", task.ID, map[string]any{
			"unit_id": task.UnitID,
		})
		return task, err
	})
}

func UpdateCleaningTaskStatus(ctx context.Context, prop *models.Property, actor *models.User, taskID int64, next models.CleaningTaskStatus, canInspect bool) (models.CleaningTask, error) {
	if next == models.CleaningInspected && !canInspect {
		return models.CleaningTask{}, ErrInspectPermissionRequired
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.CleaningTask, error) {
		task, err := lockCleaningTask(ctx, prop.ID, taskID)
		if err != nil {
			return models.CleaningTask{}, err
		}
		if blocked, err := isUnitBlockedOnDate(ctx, prop.ID, task.UnitID, prop.BusinessDate); err != nil || blocked {
			if err != nil {
				return models.CleaningTask{}, err
			}
			return models.CleaningTask{}, ErrUnitBlockedForCleaning
		}
		if !task.Status.CanTransitionTo(next) {
			return models.CleaningTask{}, ErrCleaningTransitionInvalid
		}

		prev := task.Status
		applyCleaningStatusFields(ctx, &task, next, actor)
		if err := model.Save(ctx, &task); err != nil {
			return models.CleaningTask{}, err
		}
		if _, err := db.Exec(ctx, "update units set housekeeping_status = ?, updated_at = now() where id = ? and property_id = ?",
			string(next.HousekeepingEquivalent()), task.UnitID, prop.ID); err != nil {
			return models.CleaningTask{}, err
		}
		if err := setActiveDormBedsStatusTx(ctx, task.UnitID, next.HousekeepingEquivalent(), actor, date.Now(ctx)); err != nil {
			return models.CleaningTask{}, err
		}

		if next == models.CleaningClean {
			if err := recordRoomWebhook(ctx, prop.ID, task, models.WebhookRoomCleaned); err != nil {
				return task, err
			}
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "cleaning_task.status_changed", "cleaning_task", task.ID, map[string]any{
			"unit_id": task.UnitID, "from": prev, "to": next,
		})
		return task, err
	})
}

func applyCleaningStatusFields(ctx context.Context, task *models.CleaningTask, next models.CleaningTaskStatus, actor *models.User) {
	now := date.Now(ctx)
	task.Status = next
	switch next {
	case models.CleaningPending:
		task.FinishedAt = nil
		task.InspectedAt = nil
		task.InspectedBy = nil
	case models.CleaningInProgress:
		if task.StartedAt == nil {
			task.StartedAt = &now
		}
		task.FinishedAt = nil
	case models.CleaningClean:
		if task.FinishedAt == nil {
			task.FinishedAt = &now
		}
		task.InspectedAt = nil
		task.InspectedBy = nil
	case models.CleaningInspected:
		if task.FinishedAt == nil {
			task.FinishedAt = &now
		}
		task.InspectedAt = &now
		if actor != nil {
			task.InspectedBy = new(actor.ID)
		}
	}
}

func UpdateCleaningTaskAssignment(ctx context.Context, prop *models.Property, actor *models.User, taskID int64, assignedTo *int64, isPriority bool, clearMaintenance bool) (models.CleaningTask, error) {
	task, err := db.TransactionValue(ctx, func(ctx context.Context) (models.CleaningTask, error) {
		task, err := lockCleaningTask(ctx, prop.ID, taskID)
		if err != nil {
			return models.CleaningTask{}, err
		}
		if assignedTo != nil {
			if err := ensureActivePropertyMember(ctx, prop.ID, *assignedTo); err != nil {
				return models.CleaningTask{}, err
			}
		}

		task.AssignedTo = assignedTo
		task.IsPriority = isPriority
		if clearMaintenance {
			task.NeedsMaintenance = false
		}
		if err := model.Save(ctx, &task); err != nil {
			return models.CleaningTask{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "cleaning_task.assigned", "cleaning_task", task.ID, map[string]any{
			"unit_id": task.UnitID, "assigned_to": assignedTo, "is_priority": isPriority,
		})
		return task, err
	})
	if err != nil {
		return models.CleaningTask{}, err
	}
	if task.AssignedTo != nil {
		_ = core.NotifyCleaningAssigned(ctx, prop, actor, task)
	}
	return task, nil
}

func UpdateCleaningTaskNotes(ctx context.Context, prop *models.Property, actor *models.User, taskID int64, remark *string, raiseMaintenance bool) (models.CleaningTask, error) {
	var newFlag bool
	task, err := db.TransactionValue(ctx, func(ctx context.Context) (models.CleaningTask, error) {
		task, err := lockCleaningTask(ctx, prop.ID, taskID)
		if err != nil {
			return models.CleaningTask{}, err
		}

		cleanRemark := strings.TrimSpace(core.DerefString(remark))
		if cleanRemark == "" {
			task.Remark = nil
		} else {
			task.Remark = &cleanRemark
		}
		newFlag = raiseMaintenance && !task.NeedsMaintenance
		if raiseMaintenance {
			task.NeedsMaintenance = true
		}
		if err := model.Save(ctx, &task); err != nil {
			return models.CleaningTask{}, err
		}

		if newFlag {
			if err := recordRoomWebhook(ctx, prop.ID, task, models.WebhookRoomMaintenanceFlagged); err != nil {
				return task, err
			}
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "cleaning_task.notes_updated", "cleaning_task", task.ID, map[string]any{
			"unit_id": task.UnitID, "needs_maintenance": task.NeedsMaintenance,
		})
		return task, err
	})
	if err != nil {
		return models.CleaningTask{}, err
	}
	if newFlag {
		_ = core.NotifyUnitNeedsMaintenance(ctx, prop, actor, task)
	}
	return task, nil
}

func lockCleaningTask(ctx context.Context, propertyID, taskID int64) (models.CleaningTask, error) {
	return db.SelectOne[models.CleaningTask](
		ctx, "select * from cleaning_tasks where id = ? and property_id = ? for update", taskID, propertyID,
	)
}

func isUnitBlockedOnDate(ctx context.Context, propertyID, unitID int64, d date.Date) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_blocks
			where property_id = ? and unit_id = ? and bed_id is null and completed_at is null
			  and starts_on <= ? and ends_on >= ?
		)
	`, propertyID, unitID, d, d)
}

func ensureActivePropertyMember(ctx context.Context, propertyID, userID int64) error {
	ok, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from property_memberships pm
			join users u on u.id = pm.user_id
			where pm.property_id = ? and pm.user_id = ?
			  and pm.deactivated_at is null and u.deactivated_at is null
		)
	`, propertyID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrAssigneeNotInProperty
	}
	return nil
}
