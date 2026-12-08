package portal_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type portalFixture struct {
	client   *laraveltest.Client
	prop     models.Property
	staff    models.User
	company  models.Company
	user     models.User
	password string
}

func newPortalFixture(t *testing.T) portalFixture {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.TravelTo(time.Date(2026, 10, 14, 2, 0, 0, 0, time.UTC))
	return makePortalCompany(t, client, "bookings@example.test")
}

func makePortalCompany(t *testing.T, client *laraveltest.Client, email string) portalFixture {
	t.Helper()
	prop := client.Create(factories.Property, func(p *models.Property) {
		p.Status, p.BusinessDate = models.PropertyLive, date.Date{Year: 2026, Month: 10, Day: 14}
	})
	staff := client.Create(factories.OwnerOf(prop))
	company := client.Create(factories.Company.For("property", prop), func(c *models.Company) {
		c.PortalCancelCutoffDays = new(7)
	})
	credential, err := access.UpdateCompanyPortal(client.Context(), &prop, &staff, company.ID, &email, company.PortalCancelCutoffDays)
	if err != nil || credential == nil {
		t.Fatalf("set portal login: %+v, %v", credential != nil, err)
	}
	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedPropertyDefaults(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	return portalFixture{client, prop, staff, company, user, credential.Password}
}

func (f portalFixture) base() string { return "/portal/" + f.prop.Code }

func (f portalFixture) companyURL() string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", f.prop.Code, f.company.ID)
}

func (f portalFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(f.client.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *portalFixture) ready(t *testing.T) {
	t.Helper()
	f.exec(t, "update users set must_change_password = false, temporary_password_expires_at = null where id = ?", f.user.ID)
	f.user.MustChangePassword, f.user.TemporaryPasswordExpiresAt = false, nil
}

func mustCreate[T any](t *testing.T, c *laraveltest.Client, row *T) {
	t.Helper()
	if err := model.Create(c.Context(), row); err != nil {
		t.Fatal(err)
	}
}

func (f portalFixture) group(t *testing.T, companyID int64, amount string) (models.StayGroup, models.Folio) {
	t.Helper()
	guest := f.client.Create(factories.Guest.For("property", f.prop))
	group := models.StayGroup{PropertyID: f.prop.ID, CompanyID: &companyID,
		BookerID: guest.ID, Reference: fmt.Sprintf("BOOK-%d", guest.ID), BillingMode: models.BillingMasterPays}
	mustCreate(t, f.client, &group)
	folio := models.Folio{PropertyID: f.prop.ID, MasterStayGroupID: &group.ID, PayerCompanyID: &companyID,
		Number: fmt.Sprintf("F-%d", group.ID), Status: models.FolioOpen}
	mustCreate(t, f.client, &folio)
	if amount != "" {
		f.client.Create(factories.FolioLine.For("folio", folio), func(line *models.FolioLine) {
			line.UnitAmount, line.Amount = numeric.MustParse(amount), numeric.MustParse(amount)
			line.PostingDate, line.ServiceDate = f.prop.BusinessDate, f.prop.BusinessDate
		})
	}
	return group, folio
}

func (f portalFixture) invoice(t *testing.T, companyID int64, amount, due string, folioID *int64) models.ArInvoice {
	t.Helper()
	dueOn, err := date.Parse(due)
	if err != nil {
		t.Fatal(err)
	}
	return f.client.Create(factories.ArInvoice, func(invoice *models.ArInvoice) {
		invoice.PropertyID, invoice.CompanyID, invoice.CreatedBy = f.prop.ID, companyID, f.staff.ID
		invoice.Amount, invoice.DueOn, invoice.FolioID = numeric.MustParse(amount), &dueOn, folioID
	})
}

func (f portalFixture) bookingURL(group models.StayGroup) string {
	return fmt.Sprintf("%s/bookings/%d", f.base(), group.ID)
}
