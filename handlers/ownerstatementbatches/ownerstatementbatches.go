package ownerstatementbatches

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type IssueAllForm struct {
	Month string `json:"month"`
}

func (f *IssueAllForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Month, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[IssueAllForm]()
	if err != nil {
		return web.Fail(err)
	}
	month, err := actions.ParseStatementMonth(form.Month)
	if err != nil {
		return web.Invalid("month", err.Error())
	}

	issued, skipped, err := actions.IssueAllOwnerStatements(r, prop, models.CurrentUser(r), month)
	if err != nil {
		if errors.Is(err, actions.ErrStatementMonthNotCompleted) {
			return web.Invalid("month", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Issued %d statement(s); %d already up to date.", issued, skipped))
	return web.Redirect("/p/" + prop.Code + "/finance/owner-statements?month=" + month.Format("2006-01"))
}
