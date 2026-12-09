package termsdocuments

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type CreateForm struct {
	Name string `json:"name"`
}

func (f *CreateForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	doc, err := ledger.CreateTermsDocument(r, prop, models.CurrentUser(r), models.TermsKindRegistration, form.Name)
	if err != nil {
		if errors.Is(err, ledger.ErrTermsDocumentNameEmpty) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Terms document created.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/registration-card?document_id=%d", prop.Code, doc.ID))
}

func Destroy(r *web.Request) *web.Response {
	docID, err := r.PathInt("document")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if err := ledger.DeleteTermsDocument(r, prop, models.CurrentUser(r), docID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrTermsDocumentDeleteDeny) {
			return web.Invalid("document", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Terms document deleted.")
	return web.Redirect("/p/" + prop.Code + "/settings/registration-card")
}
