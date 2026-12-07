package access_test

import (
	"encoding/csv"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/integrations/staffsheet"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestBulkStaffCreateIssuesTemporaryPasswordsOnce(t *testing.T) {
	now := time.Date(2026, 10, 14, 3, 0, 0, 0, time.UTC)
	client := tests.New(t).TravelTo(now)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOperations).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := "/p/" + prop.Code + "/settings/staff/bulk"
	staff := client.ActingAs(&owner)
	staff.Get(base).AssertOK().AssertInertia("Settings/StaffBulk").AssertProp("maxRows", 200)
	payload := map[string]any{"format": "csv", "rows": []map[string]any{
		{"name": "Ali Hassan", "email": "Ali@Hotel.com", "role_id": role.ID},
		{"name": "Siti Aminah", "email": "siti@hotel.com", "role_id": role.ID},
	}}
	response := staff.PostJSON(base, payload).AssertOK().AssertDownload("roommah-staff.csv").AssertHeader("Cache-Control", "private, no-store")
	rows, err := csv.NewReader(strings.NewReader(response.Body)).ReadAll()
	if err != nil || len(rows) != 3 || len(rows[1]) != 7 {
		t.Fatalf("expected two credential rows, parse error %v", err)
	}
	ali, err := model.Query[models.User]().WhereEq("email", "ali@hotel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !ali.MustChangePassword || ali.EmailVerifiedAt == nil || ali.TemporaryPasswordExpiresAt == nil ||
		!ali.TemporaryPasswordExpiresAt.Equal(now.AddDate(0, 0, 14)) || ali.Password == rows[1][4] {
		t.Fatal("expected a hashed, verified temporary account expiring in 14 days")
	}
	client.NewBrowser().Post("/login", url.Values{"email": {ali.Email}, "password": {rows[1][4]}}).AssertRedirect("/account/password")
	staff.PostJSON(base, payload).AssertInvalid("rows.0.email", "rows.1.email").AssertDontSee(rows[1][4])
}

func TestBulkStaffCreateRejectsWholeBatch(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOperations).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@hotel.com" })
	base := "/p/" + prop.Code + "/settings/staff/bulk"
	client.ActingAs(&manager).PostJSON(base, map[string]any{"rows": []map[string]any{
		{"name": "Ali", "email": "ali@hotel.com", "role_id": role.ID},
		{"name": "Ali again", "email": "ALI@hotel.com", "role_id": role.ID},
		{"name": "Taken", "email": "taken@hotel.com", "role_id": ownerRole.ID},
		{"name": "", "email": "not-an-email", "role_id": 0},
	}}).AssertInvalid("rows.1.email", "rows.2.email", "rows.2.role_id", "rows.3.name", "rows.3.email", "rows.3.role_id")
	exists, err := model.Query[models.User]().WhereEq("email", "ali@hotel.com").Exists(client.Context())
	if err != nil || exists {
		t.Fatalf("invalid batch must save no accounts (exists %v, error %v)", exists, err)
	}
}

func TestBulkStaffImportPreviewsRows(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	operations := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	other := client.Create(factories.Property)
	base := "/p/" + prop.Code + "/settings/staff"
	csvFile := webtest.File{Field: "file", Name: "staff.csv", Content: []byte("Name, Email ,ROLE\nAli Hassan,Ali@Hotel.com,operations\nSiti,siti@hotel.com,Chef\n")}
	client.ActingAs(&operations).Upload(base+"/import", nil, csvFile).AssertForbidden()
	staff := client.ActingAs(&owner).WithHeader("Accept", "application/json")
	staff.Upload("/p/"+other.Code+"/settings/staff/import", nil, csvFile).AssertNotFound()
	staff.Upload(base+"/import", nil, csvFile).AssertOK().AssertJSONCount("rows", 2).
		AssertJSONPath("rows.0.email", "ali@hotel.com").AssertJSONPath("rows.1.role_id", nil)
	workbook, err := staffsheet.Write([][]string{{"name", "email", "role"}, {"Mei", "Mei@Hotel.com", "Cleaning"}})
	if err != nil {
		t.Fatal(err)
	}
	staff.Upload(base+"/import", nil, webtest.File{Field: "file", Name: "staff.xlsx", Content: workbook}).
		AssertOK().AssertJSONPath("rows.0.email", "mei@hotel.com").AssertJSONPath("rows.0.problem", nil)
	staff.Get(base + "/import-template/csv").AssertDownload("staff-import.csv").AssertSee("name,email,role")
	staff.Get(base + "/import-template/xlsx").AssertDownload("staff-import.xlsx")
	staff.Get(base + "/import-template/pdf").AssertNotFound()
	client.AssertDatabaseCount("property_memberships", 2)
}
