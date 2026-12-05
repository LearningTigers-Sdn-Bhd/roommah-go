package einvoices

import (
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/einvoice"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	q := r.URL.Query()
	search, kind, status := strings.TrimSpace(q.Get("search")), q.Get("kind"), q.Get("status")
	page, _ := strconv.Atoi(q.Get("page"))
	page = max(1, min(page, 100000))
	rows, err := db.Select[models.EInvoiceSubmission](r, `
        select e.* from e_invoice_submissions e
        left join folios f on f.property_id = e.property_id and f.id = e.folio_id
        left join stays s on s.property_id = e.property_id and s.id = f.stay_id
        where e.property_id = ? and (? = '' or e.kind = ?) and (? = '' or e.status = ?)
        and (? = '' or (e.number || ' ' || e.buyer_name || ' ' || coalesce(s.reference, '') || ' ' ||
            coalesce(f.invoice_number, '')) ilike '%' || ? || '%')
        order by e.id desc limit 51 offset ?
    `, property.ID, kind, kind, status, status, search, search, (page-1)*50)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := einvoice.Settings(r, property.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EInvoices/Index", inertia.Props{"rows": rows[:min(len(rows), 50)], "hasNext": len(rows) > 50,
		"page": page, "search": search, "kind": kind, "status": status, "base": "/p/" + property.Code + "/finance/e-invoices",
		"settingsUrl": "/p/" + property.Code + "/settings/e-invoicing", "currency": property.Currency,
		"canManage": guards.HasPermission(r, models.PermEInvoiceManage), "ready": einvoice.Ready(r, property, settings),
		"previousMonth": einvoice.PreviousMonth(r, property.ID).Format("2006-01")})
}

func Show(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	id, err := r.PathInt("einvoice")
	if err != nil {
		return web.Fail(err)
	}
	row, err := einvoice.Find(r, p.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	return showDocument(r, p, row)
}

func showDocument(r *web.Request, p *models.Property, row models.EInvoiceSubmission) *web.Response {
	notes, err := model.Query[models.EInvoiceSubmission]().WhereEq("property_id", p.ID).WhereEq("original_id", row.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	folios, err := einvoice.ConsolidatedFolios(r, row)
	if err != nil {
		return web.Fail(err)
	}
	var credited numeric.Decimal
	hasActiveNotes := false
	for _, note := range notes {
		if note.Status != models.EInvoiceRejected && note.Status != models.EInvoiceCancelled {
			credited = credited.Add(note.Total)
			hasActiveNotes = true
		}
	}
	settings, err := einvoice.Settings(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	canManage := guards.HasPermission(r, models.PermEInvoiceManage)
	return inertia.Render("EInvoices/Show", inertia.Props{"document": row, "notes": notes, "folios": folios,
		"currency": p.Currency, "base": "/p/" + p.Code + "/finance/e-invoices", "propertyCode": p.Code,
		"verificationUrl": einvoice.VerificationURL(row), "credited": credited, "requestKey": core.RandomHexToken(16),
		"ready": einvoice.Ready(r, p, settings) && settings.Sandbox == row.Sandbox, "canManage": canManage,
		"canCancel":           canManage && !hasActiveNotes && einvoice.CanCancel(r, row),
		"cancellationPending": row.CancelKey != nil && !row.CancelFailed && row.Status == models.EInvoiceValid,
	})
}
