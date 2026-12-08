package portal_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/access"
	"app/database/factories"
	"app/models"
)

func TestCompanyPortalLoginLifecycle(t *testing.T) {
	f := newPortalFixture(t)
	staff := f.client.ActingAs(&f.staff)
	path := f.companyURL() + "/portal"
	ctx := f.client.Context()

	if f.user.Password == f.password || !f.user.IsCompanyUser || f.user.EmailVerifiedAt == nil || !f.user.MustChangePassword {
		t.Fatal("portal user should have a verified account with a hashed temporary password")
	}
	staff.Get(path).AssertOK().AssertInertia("Finance/CityLedger/Companies/Portal").AssertDontSee(f.password)
	res := staff.PostJSON(path+"/reset", nil).AssertOK().AssertHeader("Cache-Control", "private, no-store")
	var handoff struct {
		Credential access.CompanyPortalCredential `json:"credential"`
	}
	if err := json.Unmarshal([]byte(res.Body), &handoff); err != nil || handoff.Credential.Password == "" || handoff.Credential.Password == f.password {
		t.Fatalf("reset did not return a new password: %v", err)
	}

	staff.Post("/logout", nil).AssertRedirect("/login")
	f.client.From("/login").Post("/login", url.Values{"email": {f.user.Email}, "password": {f.password}}).AssertInvalid("email")
	f.client.Post("/login", url.Values{"email": {f.user.Email}, "password": {handoff.Credential.Password}}).
		AssertRedirect("/account/password")
	f.client.Get("/portal").AssertRedirect("/account/password")
	change := "New-Portal-Pass-27!"
	f.client.Put("/account/password", url.Values{
		"current_password": {handoff.Credential.Password}, "password": {change}, "password_confirmation": {change},
	}).AssertRedirect("/portal").AssertOK().AssertInertia("Portal/Landing")

	f.ready(t)
	f.client.ActingAs(&f.staff).From(path).PostJSON(path+"/reset", nil).AssertInvalid("portal_email")
	f.client.ActingAs(&f.staff).From(path).PutJSON(path, map[string]any{
		"portal_email": f.staff.Email, "portal_cancel_cutoff_days": 7,
	}).AssertInvalid("portal_email")
	link, err := access.OpenCompanyLink(ctx, f.prop.ID, f.company.ID)
	if err != nil || link == nil || link.UserID != f.user.ID {
		t.Fatalf("invalid login change replaced the existing link: %v, %v", link, err)
	}
	f.client.ActingAs(&f.staff).Put(path, url.Values{"portal_email": {""}}).AssertRedirect(path)
	f.client.ActingAs(&f.user).Get(f.base()).AssertNotFound()
}

func TestPortalAccessLinksAndDashboards(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	other := makePortalCompany(t, f.client, "other@example.test")
	other.ready(t)
	another := f.client.Create(factories.Company.For("property", f.prop))
	otherGroup, _ := f.group(t, another.ID, "200.00")
	foreignGroup, _ := other.group(t, other.company.ID, "200.00")
	foreignInvoice := f.invoice(t, another.ID, "200.00", "2026-11-13", nil)
	ctx := f.client.Context()

	portal := f.client.ActingAs(&f.user)
	dash := portal.Get(f.base()).AssertOK().AssertInertia("Portal/Property").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("companyPortalProperty.code", f.prop.Code)
	})
	if !strings.Contains(dash.Body, f.company.Name) {
		t.Fatal("dashboard did not include the company name")
	}
	for _, path := range []string{
		"/p/" + f.prop.Code + "/stays", "/p/" + f.prop.Code, "/owner/" + f.prop.Code,
		f.bookingURL(otherGroup), f.bookingURL(foreignGroup), other.base(), other.bookingURL(foreignGroup),
		fmt.Sprintf("%s/statements/invoices/%d/pdf", f.base(), foreignInvoice.ID),
	} {
		portal.Get(path).AssertNotFound()
	}

	newCompany := f.client.Create(factories.Company.For("property", other.prop))
	cred, err := access.UpdateCompanyPortal(ctx, &other.prop, &other.staff, newCompany.ID, &f.user.Email, nil)
	if err != nil || cred != nil {
		t.Fatalf("linking an existing login should only invite: %v", err)
	}
	link, err := access.OpenCompanyLink(ctx, other.prop.ID, newCompany.ID)
	if err != nil || link == nil || link.Status != models.CompanyUserPending {
		t.Fatalf("expected pending link: %v, %v", link, err)
	}
	path := fmt.Sprintf("/portal/links/%d", link.ID)
	f.client.ActingAs(&other.user).Post(path+"/accept", nil).AssertNotFound()
	f.client.ActingAs(&f.user).Get(other.base()).AssertNotFound()
	staffPath := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/portal", other.prop.Code, newCompany.ID)
	f.client.ActingAs(&other.staff).Post(staffPath+"/resend", nil).AssertRedirect(staffPath)
	f.client.ActingAs(&f.user).Post(path+"/decline", nil).AssertRedirect("/portal")
	f.client.ActingAs(&f.user).Post(path+"/accept", nil).AssertNotFound()

	if _, err := access.UpdateCompanyPortal(ctx, &other.prop, &other.staff, newCompany.ID, &f.user.Email, nil); err != nil {
		t.Fatal(err)
	}
	link, err = access.OpenCompanyLink(ctx, other.prop.ID, newCompany.ID)
	if err != nil || link == nil {
		t.Fatalf("expected replacement invitation: %v", err)
	}
	f.client.ActingAs(&f.user).Post(fmt.Sprintf("/portal/links/%d/accept", link.ID), nil).AssertRedirect("/portal")
	f.client.ActingAs(&f.user).Get(other.base()).AssertOK()
	f.client.ActingAs(&f.user).Get(other.bookingURL(foreignGroup)).AssertNotFound()
	f.exec(t, "update properties set status = 'suspended' where id = ?", other.prop.ID)
	f.client.ActingAs(&f.user).Get(other.base()).AssertNotFound()
}

func TestPortalCompanyDetailsAndVoidDocuments(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	ctx := f.client.Context()
	base := f.base() + "/company"
	f.client.ActingAs(&f.user).Put(base, url.Values{
		"contact_email": {"acct@example.test"}, "tin": {"TIN-123"}, "profile_managed_by_company": {"true"},
	}).AssertRedirect(base)
	c, err := model.Find[models.Company](ctx, f.company.ID)
	if err != nil || !c.ProfileManagedByCompany || c.TIN == nil || *c.TIN != "TIN-123" {
		t.Fatalf("profile fields did not save: %+v %v", c, err)
	}
	f.client.ActingAs(&f.staff).From(f.companyURL()).Put(f.companyURL()+"/billing", url.Values{"tin": {"Different"}}).AssertRedirect(f.companyURL())
	c, err = model.Find[models.Company](ctx, f.company.ID)
	if err != nil || c.TIN == nil || *c.TIN != "TIN-123" {
		t.Fatalf("staff changed company-managed billing details: %+v %v", c, err)
	}
	f.exec(t, "update companies set status = 'suspended' where id = ?", c.ID)
	f.client.ActingAs(&f.user).Put(base, url.Values{"tin": {"TIN-456"}}).AssertRedirect(base)

	invoice := f.invoice(t, c.ID, "200.00", "2026-11-13", nil)
	f.exec(t, "update ar_invoices set status = 'void' where id = ?", invoice.ID)
	f.client.ActingAs(&f.user).Get(fmt.Sprintf("%s/statements/invoices/%d/pdf", f.base(), invoice.ID)).AssertNotFound()
	f.client.ActingAs(&f.user).Get(f.base() + "/statements/invoices").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("invoices", 0)
	})
	_, err = db.Exec(ctx, "update users set property_id = ? where id = ?", f.prop.ID, f.user.ID)
	if err == nil {
		t.Fatal("a company login was allowed to become a staff user")
	}
}

func TestAddingCompaniesHandsOffNewCredentialsOnce(t *testing.T) {
	f := newPortalFixture(t)
	staff := f.client.ActingAs(&f.staff)
	base := "/p/" + f.prop.Code + "/finance/city-ledger/companies"
	staff.PostJSON(base, map[string]any{
		"name": "New agency", "type": "travel_agent", "portal_email": "new@example.test", "portal_cancel_cutoff_days": 5,
	}).AssertOK().AssertHeader("Cache-Control", "private, no-store").AssertJSONPath("credential.email", "new@example.test")
	newUser, err := model.Query[models.User]().WhereEq("email", "new@example.test").First(f.client.Context())
	if err != nil || !newUser.IsCompanyUser {
		t.Fatalf("expected a company account: %v", err)
	}
	rows := []map[string]any{
		{"name": "First agency", "type": "travel_agent", "portal_email": "batch@example.test", "portal_cancel_cutoff_days": "8"},
		{"name": "Second agency", "type": "travel_agent", "portal_email": "batch@example.test"},
	}
	staff.From(base+"/bulk").PostJSON(base+"/bulk", map[string]any{"rows": rows}).AssertInvalid("rows.1.portal_email")
	f.client.AssertDatabaseMissing("companies", db.Values{"property_id": f.prop.ID, "name": "First agency"})
	rows[1]["portal_email"] = ""
	staff.PostJSON(base+"/bulk", map[string]any{"rows": rows}).AssertOK().AssertHeader("Cache-Control", "private, no-store").
		AssertJSONCount("credentials", 1).AssertJSONPath("credentials.0.email", "batch@example.test")
}
