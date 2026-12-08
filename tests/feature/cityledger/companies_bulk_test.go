package cityledger_test

import (
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/integrations/staffsheet"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func bulkRow(overrides map[string]any) map[string]any {
	row := map[string]any{
		"name": "Borneo Travel", "type": "travel_agent", "market": "",
		"contact_email": "", "contact_phone": "", "credit_limit": "",
		"payment_terms_days": "", "direct_bill_enabled": true,
		"brn": "", "tin": "", "sst_registration_number": "",
		"billing_address_line1": "", "billing_address_line2": "",
		"billing_city": "", "billing_postal_code": "",
		"billing_state_code": "", "billing_country_code": "",
	}
	for k, v := range overrides {
		row[k] = v
	}
	return row
}

func TestBulkAddCompaniesAndValidation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	base := companiesBase(prop)

	client.ActingAs(&ops).Get(base + "/bulk").AssertForbidden()
	client.ActingAs(&ops).PostJSON(base+"/bulk", map[string]any{"rows": []map[string]any{bulkRow(nil)}}).AssertForbidden()

	client.ActingAs(&owner).Get(base+"/bulk").AssertOK().
		AssertInertia("Finance/CityLedger/Companies/Bulk").
		AssertProp("maxRows", 200)

	client.ActingAs(&owner).PostJSON(base+"/bulk", map[string]any{"rows": []map[string]any{
		bulkRow(map[string]any{
			"contact_email": "Acc@Borneo.my", "contact_phone": "012-345 6789",
			"credit_limit": "20000", "payment_terms_days": "30", "market": "local",
		}),
		bulkRow(map[string]any{
			"name": "JKR Sabah", "type": "government", "direct_bill_enabled": false,
			"brn": "19990101", "billing_city": "Kota Kinabalu", "billing_country_code": "MY",
		}),
	}}).AssertRedirect(base)

	borneo, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("name", "Borneo Travel").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	jkr, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("name", "JKR Sabah").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if borneo.ContactEmail == nil || *borneo.ContactEmail != "acc@borneo.my" ||
		borneo.ContactPhone == nil || *borneo.ContactPhone != "+60123456789" ||
		borneo.CreditLimit == nil || borneo.CreditLimit.String() != "20000.00" ||
		borneo.Market == nil || *borneo.Market != models.CompanyMarketLocal ||
		jkr.DirectBillEnabled || jkr.BRN == nil || *jkr.BRN != "19990101" ||
		jkr.BillingCountryCode == nil || *jkr.BillingCountryCode != "MY" {
		t.Fatalf("unexpected bulk companies: borneo=%+v jkr=%+v", borneo, jkr)
	}
	createdLogs, _ := db.SelectOne[int](client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'company.created'", prop.ID)
	if createdLogs != 2 {
		t.Fatalf("expected 2 company.created logs, got %d", createdLogs)
	}

	client.ActingAs(&owner).PostJSON(base+"/bulk", map[string]any{"rows": []map[string]any{
		bulkRow(map[string]any{"name": "Alpha Co"}),
		bulkRow(map[string]any{"name": "ALPHA co"}),
		bulkRow(map[string]any{"name": "borneo travel"}),
		bulkRow(map[string]any{"name": "Agency", "type": "agency"}),
		bulkRow(map[string]any{"name": "Far Away", "billing_country_code": "XX"}),
		bulkRow(map[string]any{"name": ""}),
	}}).AssertInvalid("rows.1.name", "rows.2.name", "rows.3.type", "rows.4.billing_country_code", "rows.5.name")

	totalCompanies, _ := db.SelectOne[int](client.Context(), "select count(*) from companies where property_id = ?", prop.ID)
	if totalCompanies != 2 {
		t.Fatalf("invalid batch must save nothing, got %d companies", totalCompanies)
	}

	tooMany := make([]map[string]any, 201)
	for i := range tooMany {
		tooMany[i] = bulkRow(map[string]any{"name": fmt.Sprintf("Company %d", i+1)})
	}
	client.ActingAs(&owner).PostJSON(base+"/bulk", map[string]any{"rows": tooMany}).AssertInvalid("rows")
}

func TestBulkImportPreviewAndTemplates(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	base := companiesBase(prop)
	staff := client.ActingAs(&owner).WithHeader("Accept", "application/json")

	simpleCSV := strings.Join([]string{
		"Name, Type ,market,EMAIL,phone,credit_limit,terms_days,direct_billing,notes",
		"Borneo Travel,Travel agent, International ,Acc@Borneo.my,0123456789,20000,30,no,ignored",
		",,,,,,,,",
		"JKR Sabah,agency,overseas,,,, ,maybe,",
	}, "\n")
	staff.Upload(base+"/import", nil, webtest.File{Field: "file", Name: "companies.csv", Content: []byte(simpleCSV)}).
		AssertOK().
		AssertJSONPath("mode", "simple").
		AssertJSONCount("rows", 2).
		AssertJSONPath("rows.0.name", "Borneo Travel").
		AssertJSONPath("rows.0.type", "travel_agent").
		AssertJSONPath("rows.0.market", "international").
		AssertJSONPath("rows.0.contact_email", "acc@borneo.my").
		AssertJSONPath("rows.0.payment_terms_days", "30").
		AssertJSONPath("rows.0.direct_bill_enabled", false).
		AssertJSONPath("rows.1.type", "").
		AssertJSONPath("rows.1.market", "").
		AssertJSONPath("rows.1.direct_bill_enabled", true).
		AssertJSONPath("rows.1.problems.type", `Unknown type "agency".`).
		AssertJSONPath("rows.1.problems.market", `Unknown market "overseas". Write local or international.`).
		AssertJSONPath("rows.1.problems.direct_bill_enabled", "Write yes or no.")

	xlsx, err := staffsheet.Write([][]string{
		{"name", "type", "brn", "city", "country"},
		{"Borneo Travel", "corporate", "202001012345", "Kota Kinabalu", "malaysia"},
		{"Far Away", "corporate", "", "", "Narnia"},
	})
	if err != nil {
		t.Fatal(err)
	}
	staff.Upload(base+"/import", nil, webtest.File{Field: "file", Name: "companies.xlsx", Content: xlsx}).
		AssertOK().
		AssertJSONPath("mode", "detailed").
		AssertJSONPath("rows.0.brn", "202001012345").
		AssertJSONPath("rows.0.billing_city", "Kota Kinabalu").
		AssertJSONPath("rows.0.billing_country_code", "MY").
		AssertJSONPath("rows.1.billing_country_code", "").
		AssertJSONPath("rows.1.problems.billing_country_code", `Unknown country "Narnia".`)

	staff.Upload(base+"/import", nil, webtest.File{Field: "file", Name: "bad.csv", Content: []byte("company,type\nBorneo,corporate\n")}).
		AssertInvalid("file")
	staff.Upload(base+"/import", nil, webtest.File{Field: "file", Name: "bad.pdf", Content: []byte("%PDF-1.4")}).
		AssertInvalid("file")

	csvResp := staff.Get(base + "/bulk/template/csv?mode=simple").AssertOK().AssertDownload("companies-simple.csv")
	headers, err := csv.NewReader(strings.NewReader(csvResp.Body)).Read()
	if err != nil || len(headers) != 10 || headers[0] != "name" {
		t.Fatalf("unexpected simple csv headers: %v err=%v", headers, err)
	}
	detailedResp := staff.Get(base + "/bulk/template/csv?mode=detailed").AssertOK().AssertDownload("companies-detailed.csv")
	dHeaders, err := csv.NewReader(strings.NewReader(detailedResp.Body)).Read()
	if err != nil || len(dHeaders) != 19 || dHeaders[18] != "country" {
		t.Fatalf("unexpected detailed csv headers: %v err=%v", dHeaders, err)
	}
	staff.Get(base + "/bulk/template/xlsx?mode=detailed").AssertOK().AssertDownload("companies-detailed.xlsx")
	staff.Get(base + "/bulk/template/pdf").AssertNotFound()

	client.AssertDatabaseCount("companies", 0)
}
