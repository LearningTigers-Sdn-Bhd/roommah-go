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
	return inertia.Render("Accounting/History", inertia.Props{
		"entries": entries, "setupStatus": connection.SetupStatus(), "enabled": accounting.Ready(r, connection),
		"base": accountingconnections.Path(p),
	})
}
