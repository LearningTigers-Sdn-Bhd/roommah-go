package partners_test

import (
	"encoding/csv"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestPartnerInviteAndCrossPartnerPropertyScope(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	outsider := client.Create(factories.User)
	secondPartner := client.Create(factories.Partner, func(p *models.Partner) {
		p.CodePrefix, p.SignupCode = "BM", "Q7B4M6"
	})
	unrelated := client.Create(factories.Property, func(p *models.Property) { p.PartnerID = &secondPartner.ID })
	client.ActingAs(&outsider).Get("/admin/partners").AssertNotFound()
	client.ActingAs(&admin).Post("/admin/partners", url.Values{"name": {"Bay Hosts"}, "prefix": {"BH"}, "email": {"bay@example.test"}}).AssertRedirect("/admin/partners")
	invites := emails.Queued[mails.PartnerInvitation]()
	if len(invites) != 1 || !invites[0].HasTo("bay@example.test") {
		t.Fatal("expected a partner invitation")
	}
	link, err := url.Parse(invites[0].Mailable.AcceptURL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.Path).AssertOK().AssertInertia("Auth/AcceptPartnerInvitation").AssertProp("email", "bay@example.test")
	client.Post(link.Path, url.Values{"name": {"Bay Host"}, "password": {"RoommahPass8"}, "password_confirmation": {"RoommahPass8"}}).AssertRedirect("/partner")
	partner, err := model.Query[models.Partner]().WhereEq("code_prefix", "BH").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	own := client.Create(factories.Property, func(p *models.Property) { p.PartnerID = &partner.ID })
	client.Get("/partner").AssertInertia("Partner/Properties").AssertProp("properties.0.code", own.Code).AssertPropMissing("properties.1")
	client.Get("/partner/properties/" + unrelated.Code).AssertNotFound()
	client.Get("/partner/properties/" + own.Code).AssertOK()
	client.Post("/partner/property-batches", url.Values{"rows": {"property,owner,email\nGuest Bay,Ada,ada@example.test"}}).AssertForbidden()
}

func TestPartnerBulkPasswordsCanBeUsedOnlyBeforeExpiry(t *testing.T) {
	client := tests.New(t)
	partner := client.Create(factories.Partner, func(p *models.Partner) {
		p.CodePrefix, p.SignupCode, p.CanCreateProperties = "KT", "P8K2T7", true
	})
	member := client.Create(factories.User, func(u *models.User) { u.PartnerID = &partner.ID })
	resp := client.ActingAs(&member).Post("/partner/property-batches", url.Values{
		"rows": {"property,owner,email\nBay Home,Hana,hana@example.test\nBay Annex,Ali,ali@example.test"},
	}).AssertOK().AssertHeader("Cache-Control", "private, no-store")
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(resp.Body, "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("expected two temporary password rows: %v", err)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "partner.temporary-passwords-exported", "causer_id": member.ID})
	client.AssertDatabaseMissing("users", db.Values{"password": rows[1][3]})
	client.Post("/login", url.Values{"email": {rows[1][2]}, "password": {rows[1][3]}}).AssertRedirect("/account/password")
	client.Get("/p/" + rows[1][0] + "/stays").AssertRedirect("/account/password")
	client.Put("/account/password", url.Values{
		"current_password": {rows[1][3]}, "password": {"PersonalPass9"}, "password_confirmation": {"PersonalPass9"},
	}).AssertRedirect("/email/verify")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Travel(15 * 24 * time.Hour)
	client.From("/login").Post("/login", url.Values{"email": {rows[2][2]}, "password": {rows[2][3]}}).AssertInvalid("email")
}

func TestAdminMovesPropertyAndSignupLinkWorksWhenCreationIsOff(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	partner := client.Create(factories.Partner, func(p *models.Partner) { p.CodePrefix, p.SignupCode = "AZ", "AZ46JK" })
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)
	client.ActingAs(&admin).Put("/admin/properties/"+prop.Code+"/partner", url.Values{"partner_id": {strconv.FormatInt(partner.ID, 10)}}).
		AssertRedirect("/admin/properties?search=AZ1101")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "partner_id": partner.ID, "code": "AZ1101"})
	other := client.Create(factories.Partner, func(p *models.Partner) { p.CodePrefix, p.SignupCode = "BX", "BX46JK" })
	client.ActingAs(&admin).Put("/admin/properties/AZ1101/partner", url.Values{"partner_id": {strconv.FormatInt(other.ID, 10)}}).
		AssertInvalid("partner_id")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "partner_id": partner.ID, "code": "AZ1101"})
	client.ActingAs(&admin).Put("/admin/properties/AZ1101/partner", url.Values{"partner_id": {"0"}}).AssertRedirect("/admin/properties?search=RM1101")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "partner_id": nil})
	client.Get("/join/" + partner.SignupCode).AssertRedirect("/register")
	client.Get("/register").AssertInertia("Auth/Register").AssertProp("partnerName", partner.Name)
	client.Post("/register", url.Values{"name": {"Jun"}, "email": {"jun@example.test"}, "password": {"GuestPass77"}, "password_confirmation": {"GuestPass77"}, "property_name": {"Jun Suites"}}).AssertRedirect("/login")
	client.AssertDatabaseHas("properties", db.Values{"name": "Jun Suites", "partner_id": partner.ID, "code": "AZ1102"})
}
