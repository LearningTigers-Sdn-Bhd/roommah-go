package adminpropertysuspensions

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/onboarding"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop, res := findPropertyByCode(r)
	if res != nil {
		return res
	}

	updated, err := onboarding.SuspendProperty(r, models.CurrentUser(r), &prop)
	if err != nil {
		if errors.Is(err, onboarding.ErrPropertyAlreadySuspended) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Property %s suspended.", updated.Code))
	return web.Redirect("/admin/properties/" + updated.Code)
}

func Destroy(r *web.Request) *web.Response {
	prop, res := findPropertyByCode(r)
	if res != nil {
		return res
	}

	updated, err := onboarding.ReactivateProperty(r, models.CurrentUser(r), &prop)
	if err != nil {
		if errors.Is(err, onboarding.ErrPropertyNotSuspended) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Property %s reactivated.", updated.Code))
	return web.Redirect("/admin/properties/" + updated.Code)
}

func findPropertyByCode(r *web.Request) (models.Property, *web.Response) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return models.Property{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.Property{}, web.Fail(err)
	}

	return prop, nil
}
