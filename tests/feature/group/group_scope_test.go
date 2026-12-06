package group_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/group"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestGroupSurfacesExcludeOutOfGroupAndUnauthorizedProperties(t *testing.T) {
	client := tests.New(t)
	fx, stays, groupID := seedGroup(t, client)
	base := fmt.Sprintf("/g/%d", groupID)
	owner := fx[0].User
	for _, surface := range []string{"dashboard", "forecast", "reports", "property-reports", "timeline", "reservations"} {
		t.Run(surface, func(t *testing.T) {
			path := base + "/" + surface
			if surface == "property-reports" {
				path += "?from=" + fx[0].Prop.BusinessDate.String()
			}
			page := client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Group/Show")
			if !strings.Contains(page.Body, fx[0].Prop.Code) || !strings.Contains(page.Body, fx[1].Prop.Code) {
				t.Fatal("allowed group properties missing")
			}
			assertNoForbiddenProperty(t, page.Body, fx, stays)
		})
	}
	for _, surface := range []string{"forecast", "reports", "property-reports", "reservations"} {
		csv := client.ActingAs(&owner).Post(base+"/"+surface+"/export", url.Values{"format": {"csv"}}).AssertOK()
		assertNoForbiddenProperty(t, csv.Body, fx, stays)
	}
	for i, s := range stays {
		path := fmt.Sprintf("%s/peek/%s/%d", base, fx[i].Prop.Code, s.ID)
		if i < 2 {
			client.ActingAs(&owner).Get(path).AssertOK().AssertJSONPath("reference", s.Reference)
		} else {
			client.ActingAs(&owner).Get(path).AssertStatus(404)
		}
	}
	client.ActingAs(&owner).Get(fmt.Sprintf("%s/peek/%s/%d", base, fx[0].Prop.Code, stays[2].ID)).AssertStatus(404)
}

func TestGroupForecastDenominatorAndCacheExcludeUnauthorizedSupply(t *testing.T) {
	client := tests.New(t)
	fx, _, groupID := seedGroup(t, client)
	scope, err := group.Find(client.Context(), fx[0].User.ID, groupID)
	if err != nil {
		t.Fatal(err)
	}
	first := core.MonthStart(fx[0].Prop.BusinessDate)
	tables, err := group.ForecastTables(client.Context(), scope.Allowed(models.PermReportsView, ""), first, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 3 || tables[2].Title != "All properties" || tables[2].Rows[0][3] != "2" {
		t.Fatalf("expected exactly two allowed reservations in the group's total, got %+v", tables)
	}
	again, err := group.ForecastTables(client.Context(), scope.Allowed(models.PermReportsView, ""), first, 1)
	if err != nil || len(again) != 3 || again[2].Rows[0][3] != "2" {
		t.Fatalf("cached forecast has wrong totals: %+v (%v)", again, err)
	}
}

func assertNoForbiddenProperty(t *testing.T, body string, fx []fixtures.StayFixture, stays []models.Stay) {
	t.Helper()
	for i := 2; i < len(fx); i++ {
		if strings.Contains(body, fx[i].Prop.Code) || strings.Contains(body, fx[i].Prop.Name) || strings.Contains(body, stays[i].Reference) {
			t.Fatalf("forbidden group property %s leaked", fx[i].Prop.Code)
		}
	}
}

func seedGroup(t *testing.T, client *laraveltest.Client) ([]fixtures.StayFixture, []models.Stay, int64) {
	t.Helper()
	ctx := client.Context()
	pg := models.PropertyGroup{Name: "Harbour Group"}
	if err := model.Create(ctx, &pg); err != nil {
		t.Fatal(err)
	}
	world := make([]fixtures.StayFixture, 4)
	stays := make([]models.Stay, 4)
	for i := range world {
		fx := fixtures.CreateStayFixture(client)
		if i != 3 {
			if _, err := db.Exec(ctx, "update properties set property_group_id=? where id=?", pg.ID, fx.Prop.ID); err != nil {
				t.Fatal(err)
			}
		}
		fx.Prop.Name = fmt.Sprintf("Group property %d", i+1)
		if _, err := db.Exec(ctx, "update properties set name=? where id=?", fx.Prop.Name, fx.Prop.ID); err != nil {
			t.Fatal(err)
		}
		first := fx.Prop.BusinessDate
		stays[i] = fixtures.CreateBookedStay(t, fx, first, first.AddDays(1), client)
		stays[i].Reference = fmt.Sprintf("GROUP-BOOKING-%d", i+1)
		if _, err := db.Exec(ctx, "update stays set reference=? where id=? and property_id=?", stays[i].Reference, stays[i].ID, fx.Prop.ID); err != nil {
			t.Fatal(err)
		}
		world[i] = fx
	}
	grantGroupRole(t, client, world[0].User, world[1].Prop, models.RoleManager)
	grantGroupRole(t, client, world[0].User, world[2].Prop, models.RoleCleaning)
	grantGroupRole(t, client, world[0].User, world[3].Prop, models.RoleManager)
	return world, stays, pg.ID
}

func grantGroupRole(t *testing.T, client *laraveltest.Client, u models.User, p models.Property, role models.DefaultRole) {
	t.Helper()
	staff := fixtures.CreateStaffWithRole(t, client, p, role)
	membership, err := db.SelectOne[models.PropertyMembership](client.Context(), "select * from property_memberships where property_id=? and user_id=?", p.ID, staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PropertyMembership{PropertyID: p.ID, UserID: u.ID, RoleID: membership.RoleID}); err != nil {
		t.Fatal(err)
	}
}

func TestStaffNavOffersOnlyPermittedDestinationsAndGroupSwitcher(t *testing.T) {
	client := tests.New(t)
	fx, _, groupID := seedGroup(t, client)
	owner := fx[0].User
	page := client.ActingAs(&owner).Get("/p/" + fx[0].Prop.Code + "/reports").AssertInertia("Reports/Index")
	if !strings.Contains(page.Body, fmt.Sprintf("/g/%d", groupID)) ||
		!strings.Contains(page.Body, "/operations?tab=arrivals") || !strings.Contains(page.Body, "All properties") {
		t.Fatal("staff navigation is missing Today or the eligible property group")
	}
	cleaner := fixtures.CreateStaffWithRole(t, client, fx[0].Prop, models.RoleCleaning)
	page = client.ActingAs(&cleaner).Get("/p/" + fx[0].Prop.Code + "/cleaning").AssertInertia("Cleaning/Index")
	if strings.Contains(page.Body, fmt.Sprintf("/g/%d", groupID)) ||
		strings.Contains(page.Body, "/operations?tab=arrivals") || strings.Contains(page.Body, "/reports/folio-ledger") {
		t.Fatal("staff navigation included an unauthorised destination")
	}
}

func TestGeistFontsAreServedByTheApplication(t *testing.T) {
	client := tests.New(t)
	for _, file := range []string{"Geist.woff2", "GeistMono.woff2"} {
		font := client.Get("/fonts/" + file).AssertOK()
		if !strings.HasPrefix(font.Body, "wOF2") {
			t.Fatalf("expected a WOFF2 font for %s", file)
		}
	}
}
