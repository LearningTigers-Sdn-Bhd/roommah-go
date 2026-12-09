package operations

import (
	"context"
	"strings"

	"app/actions/core"
	"app/models"
)

type CleaningExportFilter struct {
	Mine     bool                      `json:"mine"`
	Status   models.CleaningTaskStatus `json:"status"`
	Assignee int64                     `json:"assignee"`
	IDs      []int64                   `json:"ids"`
}

func CleaningExportRows(ctx context.Context, prop *models.Property, actor *models.User, columns []string, filter CleaningExportFilter) ([][]string, error) {
	rows, err := queryCleaningBoardRows(ctx, prop.ID, prop.BusinessDate)
	if err != nil {
		return nil, err
	}
	result := make([][]string, 0, len(rows))
	selected := make(map[int64]bool, len(filter.IDs))
	for _, id := range filter.IDs {
		selected[id] = true
	}
	for _, row := range rows {
		if (filter.Mine && (actor == nil || row.AssignedTo == nil || *row.AssignedTo != actor.ID)) ||
			(filter.Assignee != 0 && (row.AssignedTo == nil || *row.AssignedTo != filter.Assignee)) ||
			(filter.Status != "" && row.Status != filter.Status) ||
			(len(selected) != 0 && !selected[row.ID]) {
			continue
		}
		task := mapCleaningTaskRow(prop.Code, row, false, false)
		values := make([]string, 0, len(columns))
		for _, col := range columns {
			values = append(values, cleaningPrintCell(task, col))
		}
		result = append(result, values)
	}
	return result, nil
}

func cleaningPrintCell(task CleaningTaskRow, key string) string {
	switch key {
	case "unit":
		value := task.UnitName + " · " + task.UnitTypeName + " · " + task.TriggerLabel
		if task.StayReference != nil {
			value += " (" + *task.StayReference + ")"
		}
		flags := []string{value}
		if task.IsPriority {
			flags = append(flags, "Priority")
		}
		if task.DoNotDisturb {
			flags = append(flags, "Do not disturb")
		}
		if task.NeedsMaintenance {
			flags = append(flags, "Maintenance")
		}
		return strings.Join(flags, " · ")
	case "status":
		if task.IsBlocked {
			return "Blocked"
		}
		return task.Status.Label
	case "schedule":
		parts := []string{"Due " + task.ScheduledDate}
		if task.NextArrival != nil {
			parts = append(parts, "Next arrival "+*task.NextArrival)
		}
		if task.StartedAt != nil {
			when := *task.StartedAt
			if task.FinishedAt != nil {
				when += " to " + *task.FinishedAt
			}
			parts = append(parts, when)
		}
		return strings.Join(parts, " · ")
	case "cleaner":
		if task.AssigneeName != nil {
			return *task.AssigneeName
		}
		return "Unassigned"
	case "remark":
		return core.DerefString(task.Remark)
	default:
		return ""
	}
}
