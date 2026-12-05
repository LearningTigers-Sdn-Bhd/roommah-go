package folios

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/einvoice"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func einvoiceProps(r *web.Request, p *models.Property, stay models.Stay, statement *ledger.FolioStatement) (inertia.Props, error) {
	if !statement.IsClosed || stay.TestBooking || !guards.HasPermission(r, models.PermEInvoiceView) {
		return nil, nil
	}
	enabled, err := einvoice.Enabled(r, p)
	if err != nil || !enabled {
		return nil, err
	}
	folioID, err := db.SelectOne[int64](r, "select id from folios where property_id = ? and stay_id = ? and status = 'closed'", p.ID, stay.ID)
	if err != nil {
		return nil, err
	}
	row, err := einvoice.ByFolio(r, p.ID, folioID)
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
	return inertia.Props{"ready": einvoice.Ready(r, p, settings), "requestKey": core.RandomHexToken(16),
		"settingsUrl": "/p/" + p.Code + "/settings/e-invoicing",
		"guestUrl":    fmt.Sprintf("/p/%s/guests/%d", p.Code, stay.GuestID),
		"action":      fmt.Sprintf("/p/%s/stays/%d/folio/e-invoices", p.Code, stay.ID)}, nil
}
