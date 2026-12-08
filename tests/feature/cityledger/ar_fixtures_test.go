package cityledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type arFixture struct {
	client  *laraveltest.Client
	prop    models.Property
	actor   models.User
	company models.Company
	group   models.StayGroup
	folio   models.Folio
}

func setupAr(t *testing.T, amount string, options ...laraveltest.Option) arFixture {
	t.Helper()
	c := tests.New(t, options...)
	p := c.Create(factories.Property, func(p *models.Property) { p.Status = models.PropertyLive })
	actor := fixtures.CreateStaffWithRole(t, c, p, models.RoleOwner)
	company := c.Create(factories.Company.For("property", p), func(m *models.Company) {
		m.Name, m.PaymentTermsDays = "Acme Sdn Bhd", new(30)
	})
	guest := c.Create(factories.Guest.For("property", p), func(g *models.Guest) { g.Name = "Tan Wei Ming" })
	group := models.StayGroup{PropertyID: p.ID, BookerID: guest.ID, CompanyID: &company.ID, Reference: "RES-AR", BillingMode: models.BillingMasterPays}
	mustArCreate(t, c, &group)
	folio := models.Folio{PropertyID: p.ID, MasterStayGroupID: &group.ID, PayerCompanyID: &company.ID, Number: "F-AR", Status: models.FolioOpen}
	mustArCreate(t, c, &folio)
	mustArCreate(t, c, &models.BusinessDate{PropertyID: p.ID, Date: p.BusinessDate, Status: models.BusinessDateOpen, OpenedAt: date.Now(c.Context())})
	f := arFixture{c, p, actor, company, group, folio}
	if amount != "" {
		f.line(t, folio, amount, nil)
	}
	return f
}

func mustArCreate[T any](t *testing.T, c *laraveltest.Client, record *T) {
	t.Helper()
	if err := model.Create(c.Context(), record); err != nil {
		t.Fatal(err)
	}
}

func (f arFixture) line(t *testing.T, folio models.Folio, amount string, edit func(*models.FolioLine)) models.FolioLine {
	t.Helper()
	return f.client.Create(factories.FolioLine.For("folio", folio), func(row *models.FolioLine) {
		row.Amount, row.UnitAmount = numeric.MustParse(amount), numeric.MustParse(amount)
		row.PostingDate, row.ServiceDate = f.prop.BusinessDate, f.prop.BusinessDate
		if edit != nil {
			edit(row)
		}
	})
}

func (f arFixture) invoice(t *testing.T, folio models.Folio) models.ArInvoice {
	t.Helper()
	doc, err := ledger.SettleToCityLedger(f.client.Context(), &f.prop, &f.actor, folio.ID)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func (f arFixture) currentInvoice(t *testing.T, id int64) ledger.ArInvoiceView {
	t.Helper()
	doc, err := ledger.FindArInvoice(f.client.Context(), &f.prop, id)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func (f arFixture) thirdParty(t *testing.T) models.Folio {
	t.Helper()
	folio := models.Folio{PropertyID: f.prop.ID, ThirdPartyStayGroupID: &f.group.ID, PayerCompanyID: &f.company.ID, Number: "F-THIRD", Status: models.FolioOpen}
	mustArCreate(t, f.client, &folio)
	return folio
}

func (f arFixture) stay(t *testing.T, status models.StayStatus) models.Stay {
	t.Helper()
	unitType := f.client.Create(factories.UnitType.For("property", f.prop))
	unit := f.client.Create(factories.Unit.For("property", f.prop).For("unit_type", unitType), func(u *models.Unit) { u.Name = "103" })
	plan := f.client.Create(factories.RatePlan.For("property", f.prop).For("unit_type", unitType))
	return f.client.Create(factories.Stay.For("property", f.prop).For("unit_type", unitType).For("unit", unit).For("rate_plan", plan), func(s *models.Stay) {
		s.StayGroupID, s.Status = &f.group.ID, status
		s.GuestID = f.group.BookerID
	})
}

func (f arFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(f.client.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func (f arFixture) invoiceURL(id int64) string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/invoices/%d", f.prop.Code, id)
}

func (f arFixture) folioURL(id int64) string {
	return fmt.Sprintf("/p/%s/folios/%d", f.prop.Code, id)
}
