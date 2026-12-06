package reports_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/actions/reports"
	"app/tests"
	"app/tests/fixtures"
)

func TestSanitizeCSVCellHandlesSpacesAndControlPrefixes(t *testing.T) {
	for _, input := range []string{" =A1", "  +23", " -25", " @example", "\t=SUM(1)", " \t -25", "  \rtext"} {
		if got := reports.SanitizeCSVCell(input); got != "'"+input {
			t.Errorf("sanitize %q = %q", input, got)
		}
	}
	for _, input := range []string{"", " ", "  Unit A", "Unit = 3", "-50.00", "-3", "120.5"} {
		if got := reports.SanitizeCSVCell(input); got != input {
			t.Errorf("sanitize %q = %q", input, got)
		}
	}
}

func TestPropertyReportExportsUseFiltersAndLogBothFormats(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	first := fx.Prop.BusinessDate.AddDays(5)
	stay := fixtures.CreateBookedStay(t, fx, first, first.AddDays(1), client)
	later := fixtures.CreateBookedStay(t, fx, first.AddDays(2), first.AddDays(3), client)
	path := "/p/" + fx.Prop.Code + "/reports/arrivals/export"
	for _, format := range []string{"csv", "pdf"} {
		res := client.ActingAs(&fx.User).Post(path, url.Values{"from": {first.String()}, "format": {format}}).AssertOK()
		if format == "csv" && (!strings.HasPrefix(res.Body, "\ufeff") || !strings.Contains(res.Body, stay.Reference) || strings.Contains(res.Body, later.Reference)) {
			t.Fatal("CSV must contain only matching rows")
		}
		if format == "pdf" && !strings.HasPrefix(res.Body, "%PDF-") {
			t.Fatal("expected a PDF response")
		}
		n, err := db.SelectOne[int](client.Context(), `
			select count(*) from activity_logs where property_id = ? and event = 'report.exported'
				and properties->>'format' = ? and properties->>'report' = 'arrivals'
				and properties->>'from' = ? and properties->>'row_count' = '1'
		`, fx.Prop.ID, format, first.String())
		if err != nil || n != 1 {
			t.Fatalf("expected one %s export event, got %d (%v)", format, n, err)
		}
	}
}
