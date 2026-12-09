package catalogues

import (
	"fmt"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := access.SeedCatalogues(r, prop); err != nil {
		return web.Fail(err)
	}

	items, err := loadCatalogueChargeItems(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}

	taxes, err := model.Query[models.Tax]().
		WhereEq("property_id", prop.ID).
		With("transaction_code").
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

	history, err := access.TransactionCodeHistory(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	codeTaxes, unitTaxes, err := taxLinks(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	dayUseTaxes, err := access.DayUseTaxIDs(r, prop.ID)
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
		"codeHistory":          history,
		"codeTaxIds":           codeTaxes,
		"unitRevenueTaxIds":    unitTaxes,
		"dayUseTaxIds":         dayUseTaxes,
		"urls":                 catalogueURLs(prop.Code),
	})
}

func loadCatalogueChargeItems(r *web.Request, propertyID int64) ([]models.ChargeItem, error) {
	items, err := model.Query[models.ChargeItem]().
		WhereEq("property_id", propertyID).
		With("transaction_code").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(items, func(item models.ChargeItem) bool {
		return item.TransactionCode != nil && item.TransactionCode.Category == models.CatFacility
	}), nil
}

func taxLinks(r *web.Request, propertyID int64) (map[int64][]int64, []int64, error) {
	codeTaxes, err := access.CodeTaxIDs(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	unitTaxes, err := access.UnitRevenueTaxIDs(r, propertyID)
	return codeTaxes, unitTaxes, err
}

func catalogueURLs(code string) map[string]string {
	return map[string]string{
		"codes":          fmt.Sprintf("/p/%s/settings/catalogues", code),
		"agentPayments":  fmt.Sprintf("/p/%s/settings/agent-payments", code),
		"discounts":      fmt.Sprintf("/p/%s/settings/discounts", code),
		"bankAccounts":   fmt.Sprintf("/p/%s/settings/bank-accounts", code),
		"chargeItems":    fmt.Sprintf("/p/%s/settings/charge-items", code),
		"taxes":          fmt.Sprintf("/p/%s/settings/taxes", code),
		"paymentMethods": fmt.Sprintf("/p/%s/settings/payment-methods", code),
		"dayUseTaxes":    fmt.Sprintf("/p/%s/settings/day-use-taxes", code),
		"unitTaxes":      fmt.Sprintf("/p/%s/settings/unit-revenue-taxes", code),
	}
}
