package companybulk

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type bulkForm struct {
	Rows []access.CompanyBulkRow `json:"rows"`
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	base := "/p/" + prop.Code + "/finance/city-ledger/companies"
	return inertia.Render("Finance/CityLedger/Companies/Bulk", inertia.Props{
		"types":   models.CompanyTypeOptions(),
		"markets": models.CompanyMarketOptions(),
		"modes": []models.EnumOption{
			{Value: "simple", Label: "Simple"},
			{Value: "detailed", Label: "Detailed"},
		},
		"countries": core.CountryOptions(),
		"maxRows":   access.MaxCompanyBulkRows,
		"currency":  prop.Currency,
		"urls": map[string]string{
			"index":        base,
			"store":        base + "/bulk",
			"import":       base + "/import",
			"templateCsv":  base + "/bulk/template/csv",
			"templateXlsx": base + "/bulk/template/xlsx",
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[bulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	created, err := access.BulkCreateCompaniesWithPortal(r, prop, models.CurrentUser(r), form.Rows)
	if invalid, ok := errors.AsType[*access.InvalidCompanyRows](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	if err != nil {
		return web.Fail(err)
	}
	path := "/p/" + prop.Code + "/finance/city-ledger/companies"
	credentials := make([]*access.CompanyPortalCredential, 0)
	for _, result := range created {
		if result.Credential != nil {
			credentials = append(credentials, result.Credential)
		}
	}
	if len(credentials) > 0 || r.Header.Get("X-Roommah-Credential-Handoff") == "1" {
		return web.JSON(map[string]any{"url": path, "credentials": credentials}).WithHeader("Cache-Control", "private, no-store")
	}
	label := fmt.Sprintf("%d companies added.", len(created))
	if len(created) == 1 {
		label = "1 company added."
	}
	inertia.Flash(r, "toast", label)
	return web.Redirect(path)
}
