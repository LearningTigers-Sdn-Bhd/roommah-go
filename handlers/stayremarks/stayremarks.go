package stayremarks

import (
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type RemarksForm struct {
	Housekeeping string `json:"housekeeping"`
	Dietary      string `json:"dietary"`
	Package      string `json:"package"`
	Payment      string `json:"payment"`
}

func (f *RemarksForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Housekeeping, rule.Max(500)),
		rule.Field(&f.Dietary, rule.Max(500)),
		rule.Field(&f.Package, rule.Max(500)),
		rule.Field(&f.Payment, rule.Max(500)),
	)
}

func Update(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RemarksForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	remarks := map[models.RemarkKind]string{
		models.RemarkHousekeeping: form.Housekeeping,
		models.RemarkDietary:      form.Dietary,
		models.RemarkPackage:      form.Package,
		models.RemarkPayment:      form.Payment,
	}
	if _, err := actions.SaveStayRemarks(r, prop, models.CurrentUser(r), stayID, remarks); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stayID, 10))
}
