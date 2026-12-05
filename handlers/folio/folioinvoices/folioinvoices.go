package folioinvoices

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
)

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := ledger.BuildFolioInvoice(r, prop, stayID)
	if db.IsNotFound(err) || errors.Is(err, ledger.ErrInvoiceNotAvailable) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Stays/Invoice", inertia.Props{
		"invoice": invoice,
		"urls": map[string]string{
			"folio": fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID),
		},
	})
}
