package arpayments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger/citycompanies"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	const pageSize = 25
	companyID, err := r.PathInt("company")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	company, err := access.FindCompany(r, prop.ID, companyID)
	if err != nil {
		return web.Fail(err)
	}
	page := max(1, min(r.Page(pageSize).Number, 100000))
	payments, err := ledger.ArPaymentIndex(r, prop.ID, companyID, (page-1)*pageSize, pageSize+1)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := ledger.CompanyArBalance(r, prop.ID, companyID)
	if err != nil {
		return web.Fail(err)
	}
	canRecord := prop.Status == models.PropertyLive && guards.HasPermission(r, models.PermCityLedgerPayment)
	methods := []models.PaymentMethodConfig{}
	if canRecord {
		methods, err = ledger.ArPaymentMethods(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	proofs, err := ledger.PaymentProofs(r, ledger.PaymentProofScope{PropertyID: prop.ID, CompanyID: companyID})
	if err != nil {
		return web.Fail(err)
	}
	var proofMethods []models.PaymentMethodConfig
	if canRecord && len(proofs) > 0 {
		proofMethods, err = ledger.PaymentProofMethods(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	detail := citycompanies.BuildDetail(prop.Code, company)
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Companies/Payments", inertia.Props{
		"company": detail, "urls": citycompanies.CompanyURLs(prop.Code, companyID),
		"payments": payments[:min(pageSize, len(payments))], "balance": balance.Round(2),
		"page": page, "more": len(payments) > pageSize, "methods": methods,
		"currency": prop.Currency, "businessDate": prop.BusinessDate,
		"paymentProofs": proofs, "proofMethods": proofMethods,
		"canManage": guards.HasPermission(r, models.PermCompanyManage), "canRecord": canRecord,
		"canAllocate": prop.Status == models.PropertyLive && guards.HasPermission(r, models.PermCityLedgerAllocate),
	})
}
