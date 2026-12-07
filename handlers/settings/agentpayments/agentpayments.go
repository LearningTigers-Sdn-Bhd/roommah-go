package agentpayments

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := core.AgentPropertySettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	companies, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/AgentPayments", inertia.Props{
		"terms": core.DefaultAgentPaymentTerms(settings), "companies": companies, "url": editURL(prop),
		"companiesUrl":  "/p/" + prop.Code + "/settings/companies",
		"cataloguesUrl": "/p/" + prop.Code + "/settings/catalogues",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[core.AgentPaymentTerms]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if err := core.SaveAgentPaymentTerms(r, prop, models.CurrentUser(r), form); err != nil {
		if errors.Is(err, core.ErrAgentPaymentTerms) {
			return web.Invalid("percent", err.Error())
		}
		return web.Fail(err)
	}
	return web.Redirect(editURL(prop))
}

func editURL(prop *models.Property) string {
	return "/p/" + prop.Code + "/settings/agent-payments"
}
