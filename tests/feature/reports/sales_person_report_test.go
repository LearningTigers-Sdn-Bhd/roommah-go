package reports_test

import (
	"fmt"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestSalesPersonReportDimensions(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 10, 12, 3, 0, 0, 0, time.UTC))
	f := fixtures.CreateStayFixture(client)
	aina := client.Create(factories.OwnerOf(f.Prop), func(u *models.User) { u.Name = "Aina" })
	day := f.Prop.BusinessDate
	stay := fixtures.CreateBookedStay(t, f, day, day.AddDays(1), client)
	fixtures.CreateBookedStay(t, f, day.AddDays(1), day.AddDays(2), client)
	base := "/p/" + f.Prop.Code
	client = client.ActingAs(&f.User)
	client.PutJSON(fmt.Sprintf("%s/stays/%d/sales-person", base, stay.ID), map[string]any{"sales_person_id": aina.ID}).AssertRedirectContains("/stays/")
	client.Get(base+"/reports/arrivals?sales_person=true").AssertInertia("Reports/Show").
		AssertProp("result.sections.0.columns.13.label", "Sales person").AssertProp("result.sections.0.rows.0.13", "Aina")
	client.Get(base+"/reports/booking-performance?group=sales-person").AssertInertia("Reports/Show").
		AssertProp("result.sections.0.columns.0.label", "Sales person").AssertProp("result.sections.0.rows.0.0", "Aina").
		AssertProp("result.sections.0.rows.1.0", "No sales person")
}
