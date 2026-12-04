package catalogues

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.SeedCatalogues(r, prop); err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.ChargeItem]().
		WhereEq("property_id", prop.ID).
		With("transaction_code").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	taxes, err := model.Query[models.Tax]().
		WhereEq("property_id", prop.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	methods, err := model.Query[models.PaymentMethodConfig]().
		WhereEq("property_id", prop.ID).
		With("transaction_code").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	policies, err := model.Query[models.UnitRevenuePolicy]().
		WhereEq("property_id", prop.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Catalogues", inertia.Props{
		"chargeItems":          items,
		"taxes":                taxes,
		"paymentMethods":       methods,
		"policies":             policies,
		"chargingUnitOptions":  models.ChargingUnitOptions(),
		"paymentMethodOptions": models.AddablePaymentMethodOptions(),
		"urls": map[string]string{
			"chargeItems":    fmt.Sprintf("/p/%s/settings/charge-items", prop.Code),
			"taxes":          fmt.Sprintf("/p/%s/settings/taxes", prop.Code),
			"paymentMethods": fmt.Sprintf("/p/%s/settings/payment-methods", prop.Code),
		},
	})
}
