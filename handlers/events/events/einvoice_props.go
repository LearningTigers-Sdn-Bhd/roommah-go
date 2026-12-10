package events

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/einvoice"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func einvoiceProps(r *web.Request, p *models.Property, event models.Event, statement *ledger.FolioStatement) (inertia.Props, error) {
	if !statement.IsClosed || !guards.HasPermission(r, models.PermEInvoiceView) {
		return nil, nil
	}
	enabled, err := einvoice.Enabled(r, p)
	if err != nil || !enabled {
		return nil, err
	}
	folio, err := ledger.EventFolio(r, p.ID, event.ID)
	if err != nil {
		return nil, err
	}
	row, err := einvoice.ByFolio(r, p.ID, folio.ID)
	if err != nil {
		return nil, err
	}
	if row.ID != 0 {
		statement.CanReopen = false
		return inertia.Props{"document": row, "href": fmt.Sprintf("/p/%s/finance/e-invoices/%d", p.Code, row.ID)}, nil
	}
	if !guards.HasPermission(r, models.PermEInvoiceManage) {
		return nil, nil
	}
	settings, err := einvoice.Settings(r, p.ID)
	if err != nil {
		return nil, err
	}
	props := inertia.Props{"ready": einvoice.Ready(r, p, settings), "requestKey": core.RandomHexToken(16),
		"settingsUrl": "/p/" + p.Code + "/settings/e-invoicing",
		"action":      fmt.Sprintf("/p/%s/events/%d/e-invoices", p.Code, event.ID)}
	if event.PayerCompanyID != nil {
		props["buyerLabel"] = "Company tax details"
		props["guestUrl"] = fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", p.Code, *event.PayerCompanyID)
	} else if event.PayerGuestID != nil {
		props["guestUrl"] = fmt.Sprintf("/p/%s/guests/%d", p.Code, *event.PayerGuestID)
	}
	return props, nil
}
