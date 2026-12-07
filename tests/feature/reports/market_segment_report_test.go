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

func TestMarketSegmentReportDimensions(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 10, 12, 3, 0, 0, 0, time.UTC))
	f := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	market := client.Create(factories.MarketSegment.For("property", f.Prop), func(s *models.MarketSegment) { s.Name = "Leisure" })
	base := "/p/" + f.Prop.Code
	client = client.ActingAs(&f.User)
	client.PutJSON(fmt.Sprintf("%s/stays/%d/market-segment", base, stay.ID), map[string]any{"market_segment_id": market.ID}).AssertRedirectContains("/stays/")
	client.Get(base + "/reports/arrivals").AssertInertia("Reports/Show").AssertPropMissing("result.sections.0.columns.13")
	client.Get(base+"/reports/arrivals?market_segment=true").AssertInertia("Reports/Show").
		AssertProp("result.sections.0.columns.13.label", "Market segment").AssertProp("result.sections.0.rows.0.13", "Leisure")
	client.Get(base+"/reports/booking-performance?group=market-segment").AssertInertia("Reports/Show").
		AssertProp("result.sections.0.columns.0.label", "Market segment").AssertProp("result.sections.0.rows.0.0", "Leisure")
}
