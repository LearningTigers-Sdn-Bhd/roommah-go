package citycompanies

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type oldSystemProps struct {
	InvoiceURL    string  `json:"invoiceUrl"`
	CreditURL     string  `json:"creditUrl"`
	GoLive        string  `json:"goLive"`
	LatestOldDate string  `json:"latestOldDate"`
	Headroom      *string `json:"headroom"`
}

func companyOldSystem(r *web.Request, prop *models.Property, company models.Company) (*oldSystemProps, error) {
	if prop.Status != models.PropertyLive || company.Status != models.CompanyActive || !guards.HasPermission(r, models.PermFolioManual) {
		return nil, nil
	}
	goLive, open, err := ledger.MigrationWindowInfo(r, prop)
	if !open || err != nil {
		return nil, err
	}
	root := CompanyURLs(prop.Code, company.ID)["details"] + "/old-system"
	props := &oldSystemProps{
		InvoiceURL: root + "/invoices", CreditURL: root + "/credits",
		GoLive: goLive.String(), LatestOldDate: goLive.AddDays(-1).String(),
	}
	if company.CreditLimit != nil {
		headroom, err := ledger.OldSystemInvoiceCreditHeadroom(r, prop.ID, company.ID, *company.CreditLimit)
		if err != nil {
			return nil, err
		}
		props.Headroom = new(headroom.Round(2).String())
	}
	return props, nil
}
