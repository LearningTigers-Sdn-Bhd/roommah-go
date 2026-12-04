package adminproperties

import (
	"fmt"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/models"
)

type StoreProperty struct {
	Name        string  `json:"name"`
	CountryCode *string `json:"country_code" transform:"uppercase"`
	Currency    *string `json:"currency" transform:"uppercase"`
}

func (f *StoreProperty) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.CountryCode, rule.Size(2)),
		rule.Field(&f.Currency, rule.Size(3)),
	)
}

type propertyRow struct {
	ID       int64           `json:"id"`
	Code     string          `json:"code"`
	Name     string          `json:"name"`
	Currency string          `json:"currency"`
	Status   models.Badge    `json:"status"`
	Features map[string]bool `json:"features"`
}

func Index(r *web.Request) *web.Response {
	props, err := model.Query[models.Property]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	catalog := features.Catalog()
	rows := make([]propertyRow, 0, len(props))
	for i := range props {
		p := &props[i]
		flags := make(map[string]bool, len(catalog))
		for _, info := range catalog {
			active, err := feature.For(p).Active(r, info.Flag)
			if err != nil {
				return web.Fail(err)
			}
			flags[info.Name] = active
		}
		rows = append(rows, propertyRow{
			ID:       p.ID,
			Code:     p.Code,
			Name:     p.Name,
			Currency: p.Currency,
			Status:   p.Status.Badge(),
			Features: flags,
		})
	}

	return inertia.Render("Admin/Properties", inertia.Props{
		"properties": rows,
		"storeUrl":   "/admin/properties",
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProperty]()
	if err != nil {
		return web.Fail(err)
	}

	country, currency := "MY", "MYR"
	if form.CountryCode != nil {
		country = *form.CountryCode
	}
	if form.Currency != nil {
		currency = *form.Currency
	}

	prop, err := actions.CreateProperty(r, models.CurrentUser(r), actions.CreatePropertyInput{
		Name:        form.Name,
		CountryCode: country,
		Currency:    currency,
		Prefix:      "RM",
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Property %s (%s) created.", prop.Name, prop.Code))
	return web.RedirectRoute("admin.properties.index")
}
