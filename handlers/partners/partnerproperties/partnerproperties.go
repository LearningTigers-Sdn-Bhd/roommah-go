package partnerproperties

import (
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	partner := guards.CurrentPartner(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(1, min(100000, page))
	properties, more, err := platform.PropertiesForPartner(r, partner.ID, page)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Partner/Properties", inertia.Props{
		"partner": partner, "properties": properties, "page": page, "more": more,
		"signupUrl": urls.To(r, "/join/"+partner.SignupCode),
	})
}

func Show(r *web.Request) *web.Response {
	partner := guards.CurrentPartner(r)
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("partner_id", partner.ID).WhereEq("code", code).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Partner/Property", inertia.Props{"partner": partner, "property": prop})
}
