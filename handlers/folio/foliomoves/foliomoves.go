package foliomoves

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/models"
)

type StoreMove struct {
	TargetFolioID int64                       `json:"target_folio_id"`
	LineIDs       []int64                     `json:"line_ids"`
	Schedules     []ledger.MoveScheduleChoice `json:"schedules"`
}

func (f *StoreMove) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TargetFolioID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreMove]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := ledger.MoveGroupCharges(r, guards.CurrentProperty(r), models.CurrentUser(r), groupID, form.TargetFolioID, form.LineIDs, form.Schedules)
	if err == nil {
		inertia.Flash(r, "toast", moveToastMessage(result))
	}
	return groupfolios.Respond(r, groupID, err)
}

func moveToastMessage(result ledger.MoveGroupChargesResult) string {
	switch {
	case result.ChargeCount > 0 && result.ScheduleCount > 0:
		return fmt.Sprintf("%d charges moved and %d unit schedules updated.", result.ChargeCount, result.ScheduleCount)
	case result.ScheduleCount > 0:
		return fmt.Sprintf("%d unit schedules updated.", result.ScheduleCount)
	default:
		return fmt.Sprintf("%d charges moved.", result.ChargeCount)
	}
}
