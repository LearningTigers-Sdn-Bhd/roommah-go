package portaldashboards

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/actions/portal"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response { return landing(r, r.RouteIs("portal.properties")) }

func landing(r *web.Request, all bool) *web.Response {
	userID := models.CurrentUser(r).ID
	cards, err := ledger.PortalPropertyCards(r, userID)
	if err != nil {
		return web.Fail(err)
	}
	invitations, properties := []ledger.PortalPropertyCard{}, []ledger.PortalPropertyCard{}
	for _, card := range cards {
		if card.LinkStatus == models.CompanyUserPending {
			invitations = append(invitations, card)
		} else if all || len(properties) < 5 {
			properties = append(properties, card)
		}
	}
	if all {
		return inertia.Render("Portal/Landing", inertia.Props{"properties": properties, "all": true})
	}
	arrivals, err := portal.BookingRows(r, userID, 0, true, 0, 20)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := portal.BookingRows(r, userID, 0, false, 0, 5)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Portal/Landing", inertia.Props{
		"properties": properties, "invitations": invitations, "arrivals": arrivals, "recent": recent,
	})
}

func Show(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	prop, company := scope.Property, scope.Company
	userID := models.CurrentUser(r).ID
	arrivals, err := portal.BookingRows(r, userID, prop.ID, true, 0, 20)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := portal.BookingRows(r, userID, prop.ID, false, 0, 5)
	if err != nil {
		return web.Fail(err)
	}
	invoices, err := ledger.OpenArInvoices(r, prop.ID, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	count, err := db.SelectOne[int](r, `select count(*) from stays s join stay_groups g
		on g.property_id = s.property_id and g.id = s.stay_group_id
		where s.property_id = ? and g.company_id = ? and s.status = 'confirmed'
		and s.arrival_date between ? and ?`, prop.ID, company.ID, prop.BusinessDate, prop.BusinessDate.AddDays(6))
	if err != nil {
		return web.Fail(err)
	}
	exposure, err := ledger.CompanyCreditExposure(r, prop.ID, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Portal/Property", inertia.Props{
		"company": company.Name, "status": company.Status.Label(), "canBook": company.Status == models.CompanyActive,
		"cutoff": company.PortalCancelCutoffDays, "arrivals": arrivals, "recent": recent,
		"arrivalsCount": count, "invoices": portal.InvoiceRows(invoices[:min(len(invoices), 10)]), "credit": exposure, "summary": portal.InvoiceSummary(invoices, prop.BusinessDate),
	})
}
