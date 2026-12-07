package routingrules

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ledger.RoutingRuleInput]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.CreateRoutingRule(r, prop, models.CurrentUser(r), groupID, form)
	return groupfolios.Respond(r, groupID, err)
}

func Destroy(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	ruleID, err := r.PathInt("rule")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.DeleteRoutingRule(r, prop, models.CurrentUser(r), groupID, ruleID)
	return groupfolios.Respond(r, groupID, err)
}
