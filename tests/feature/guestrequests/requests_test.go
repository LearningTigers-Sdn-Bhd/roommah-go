package guestrequests_test

import (
	"errors"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/guestrequests"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestRequestTransitionsAuditTimestampsAndClosedDate(t *testing.T) {
	client := tests.New(t)
	p, manager, unit, _ := fixtures.SeedUnitOwnerWorld(t, client)
	g, err := guestrequests.Open(client.Context(), &p, &manager, guestrequests.Intake{
		UnitID: new(unit.ID), Type: models.GuestRequestMaintenance, Source: models.GuestRequestPhone, Details: "Repair the fan.",
	})
	if err != nil {
		t.Fatal(err)
	}
	assignee := fixtures.CreateStaffWithRole(t, client, p, models.RoleCleaning)
	if err := guestrequests.Assign(client.Context(), &p, &manager, g.ID, new(assignee.ID)); err != nil {
		t.Fatal(err)
	}
	for _, next := range []models.GuestRequestStatus{models.GuestRequestInProgress, models.GuestRequestResolved} {
		if err := guestrequests.Transition(client.Context(), &p, &assignee, g.ID, next, nil); err != nil {
			t.Fatal(err)
		}
	}
	resolved, err := model.Find[models.GuestRequest](client.Context(), g.ID)
	if err != nil || resolved.ResolvedAt == nil || resolved.OpenedAt.IsZero() ||
		resolved.ResolvedBy == nil || *resolved.ResolvedBy != assignee.ID ||
		resolved.ResolvedBusinessDate == nil || *resolved.ResolvedBusinessDate != p.BusinessDate {
		t.Fatalf("missing or inaccurate resolution metadata: %+v (%v)", resolved, err)
	}
	p.BusinessDate = p.BusinessDate.AddDays(1)
	if err := guestrequests.Transition(client.Context(), &p, &manager, g.ID, models.GuestRequestOpen, nil); !errors.Is(err, guestrequests.ErrResolutionClosed) {
		t.Fatalf("expected closed resolution refusal, got %v", err)
	}
	count, err := db.SelectOne[int](client.Context(), `select count(*) from activity_logs
		where property_id=? and subject_id=? and subject_type='guest_request'
			and event in ('guest_request.opened','guest_request.assigned','guest_request.started','guest_request.resolved')`, p.ID, g.ID)
	if err != nil || count != 4 {
		t.Fatalf("expected four audited events, got %d (%v)", count, err)
	}
}

func TestSignedGuestRequestDerivesPropertyAndStay(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	foreign := fixtures.CreateStayFixture(client)
	start := fx.Prop.BusinessDate
	stay := fixtures.CreateBookedStay(t, fx, start, start.AddDays(2), client)
	if _, err := db.Exec(client.Context(), "update stays set status='checked_in' where id=? and property_id=?", stay.ID, fx.Prop.ID); err != nil {
		t.Fatal(err)
	}
	signed, err := core.BuildGuestConciergeURL(client.Context(), &fx.Prop, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{"type": {"maintenance"}, "details": {"The fan stopped."}, "property_id": {fixtures.Itoa(foreign.Prop.ID)}}
	client.Post(signed, values).AssertValid().AssertRedirectContains("/guest/")
	g, err := model.Query[models.GuestRequest]().WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil || g.PropertyID != fx.Prop.ID || g.Source != models.GuestRequestGuestApp || g.OpenedBy != nil {
		t.Fatalf("guest intake used invalid scope or source: %+v (%v)", g, err)
	}
	client.Post(parsed.Path, values).AssertStatus(403)
}

func TestRequestWritesEnforcePropertyAndRole(t *testing.T) {
	client := tests.New(t)
	p, manager, unit, _ := fixtures.SeedUnitOwnerWorld(t, client)
	other, _, foreign, _ := fixtures.SeedUnitOwnerWorld(t, client)
	cleaner := fixtures.CreateStaffWithRole(t, client, p, models.RoleCleaning)
	otherManager := fixtures.CreateStaffWithRole(t, client, other, models.RoleManager)
	base := "/p/" + p.Code + "/requests"
	payload := url.Values{"unit_id": {fixtures.Itoa(unit.ID)}, "type": {"maintenance"}, "source": {"phone"}, "details": {"Repair the door."}}
	client.ActingAs(&cleaner).Post(base, payload).AssertStatus(403)
	payload.Set("unit_id", fixtures.Itoa(foreign.ID))
	client.ActingAs(&manager).Post(base, payload).AssertStatus(404)
	payload.Set("unit_id", fixtures.Itoa(unit.ID))
	client.ActingAs(&manager).Post(base, payload).AssertValid().AssertRedirect(base)
	id, err := db.SelectOne[int64](client.Context(), "select id from guest_requests where property_id = ?", p.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&otherManager).Put("/p/"+other.Code+"/requests/"+fixtures.Itoa(id), url.Values{"action": {"resolve"}}).AssertStatus(404)
	client.ActingAs(&cleaner).Put(base+"/"+fixtures.Itoa(id), url.Values{"action": {"cancel"}, "note": {"Duplicate"}}).AssertStatus(403)
	client.ActingAs(&cleaner).Put(base+"/"+fixtures.Itoa(id), url.Values{"action": {"resolve"}}).AssertValid().AssertRedirect(base)
}
