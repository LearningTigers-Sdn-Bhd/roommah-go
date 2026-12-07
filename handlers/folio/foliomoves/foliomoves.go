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
	TargetFolioID int64   `json:"target_folio_id"`
	LineIDs       []int64 `json:"line_ids"`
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
	count, err := ledger.MoveGroupCharges(r, guards.CurrentProperty(r), models.CurrentUser(r), groupID, form.TargetFolioID, form.LineIDs)
	if err == nil {
		inertia.Flash(r, "toast", fmt.Sprintf("%d charges moved.", count))
	}
	return groupfolios.Respond(r, groupID, err)
}
