package einvoicerefreshes

import (
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/jobs"
)

func Store(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	id, err := r.PathInt("einvoice")
	if err != nil {
		return web.Fail(err)
	}
	row, err := einvoice.Find(r, property.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if row.CancelKey != nil && !row.CancelFailed {
		_, err = queue.Dispatch(r, jobs.CancelEInvoice{PropertyID: property.ID, ID: id})
	} else {
		_, err = queue.Dispatch(r, jobs.ProcessEInvoice{PropertyID: property.ID, ID: id, Refresh: true})
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(folioeinvoices.Path(property, id))
}
