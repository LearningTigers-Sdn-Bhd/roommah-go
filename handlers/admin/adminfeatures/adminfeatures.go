package adminfeatures

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/features"
	"app/models"
)

type UpdateFeature struct {
	Active bool `json:"active"`
}

type featureRow struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

func Edit(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]featureRow, 0, len(features.All))
	for _, item := range features.Catalog() {
		active, err := feature.For(&prop).Active(r, item.Flag)
		if err != nil {
			return web.Fail(err)
		}
		rows = append(rows, featureRow{Name: item.Name, Label: item.Label, Description: item.Description, Active: active})
	}
	return inertia.Render("Admin/PropertyFeatures", inertia.Props{
		"code": prop.Code, "name": prop.Name, "features": rows,
	})
}

func Update(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UpdateFeature]()
	if err != nil {
		return web.Fail(err)
	}

	changed, err := core.SetPropertyFeature(r, models.CurrentUser(r), &prop, r.PathValue("feature"), form.Active)
	if errors.Is(err, core.ErrFeatureNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if changed {
		inertia.Flash(r, "toast", "Feature flag updated.")
	}
	return web.Back()
}

func findProperty(r *web.Request) (models.Property, error) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	return model.Query[models.Property]().WhereEq("code", code).First(r)
}
