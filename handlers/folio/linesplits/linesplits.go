package linesplits

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/models"
)

type StoreSplit struct {
	Parts []ledger.SplitPart `json:"parts"`
	Key   string             `json:"key"`
}

func (f *StoreSplit) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Max(60)))
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreSplit]()
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.SplitGroupLine(r, guards.CurrentProperty(r), models.CurrentUser(r), groupID, lineID, form.Parts, form.Key)
	if err == nil {
		inertia.Flash(r, "toast", "Charge split.")
	}
	return groupfolios.Respond(r, groupID, err)
}
