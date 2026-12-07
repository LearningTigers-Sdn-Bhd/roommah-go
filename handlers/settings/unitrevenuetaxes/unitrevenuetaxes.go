package unitrevenuetaxes

import (
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/handlers/settings/chargeitemtaxes"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[chargeitemtaxes.TaxForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SetUnitRevenueTaxes(r, prop, models.CurrentUser(r), form.TaxIDs)
	return chargeitemtaxes.Respond(r, prop, err, "Unit revenue taxes saved.")
}
