package accountingsyncs

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/guards"
	"app/handlers/settings/accountingconnections"
	"app/models"
)

type syncRow struct {
	models.AccountingSync
	BusinessDate date.Date `json:"business_date"`
}

type billingRow struct {
	models.AccountingDocument
	Number      string `json:"number"`
	KindLabel   string `json:"kind_label"`
	StatusLabel string `json:"status_label"`
}

func Index(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	entries, err := db.Select[syncRow](r, `
        select x.*, b.date business_date from accounting_syncs x
        join business_dates b on b.property_id = x.property_id and b.id = x.business_date_id
        where x.property_id = ? order by b.date desc limit 30
    `, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	connection, err := accounting.Connection(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	billing, err := billingHistory(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounting/History", inertia.Props{
		"entries": entries, "setupStatus": connection.SetupStatus(), "enabled": accounting.Ready(r, connection),
		"billing": billing, "billingEnabled": accounting.CompanyBillingEnabled(r, connection),
		"base": accountingconnections.Path(p),
	})
}

func billingHistory(r *web.Request, propertyID int64) ([]billingRow, error) {
	rows, err := db.Select[billingRow](r, `
		select d.*, coalesce(i.number, p.receipt_number) number from accounting_documents d
		left join ar_invoices i on i.property_id = d.property_id and i.id = d.ar_invoice_id
		left join ar_payments p on p.property_id = d.property_id and p.id = d.ar_payment_id
		where d.property_id = ? and d.provider = 'bukku' order by d.updated_at desc, d.id desc limit 50
	`, propertyID)
	for i := range rows {
		rows[i].KindLabel = rows[i].Kind.Label()
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}
