package inventory_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/date"

	"app/actions/inventory"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCompanyBookingRatesApplyMarketAndChannel(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	local := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Market = new(models.CompanyMarketLocal) })
	unlisted := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Market = new(models.CompanyMarketLocal) })
	international := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Market = new(models.CompanyMarketInternational) })
	unset := client.Create(factories.Company.For("property", prop))
	suspended := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Status = models.CompanySuspended })
	foreign := client.Create(factories.Company.For("property", other))
	public := companyAccessPlan(client, prop, "Public", nil)
	desk := companyAccessPlan(client, prop, "Desk companies", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanAllCompanies
	})
	portal := companyAccessPlan(client, prop, "Local portal", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanAllCompanies
		p.CompanyMarket = new(models.CompanyMarketLocal)
	})
	selected := companyAccessPlan(client, prop, "Local negotiated", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanSelectedCompanies
		p.CompanyMarket = new(models.CompanyMarketLocal)
	})
	companyAccessPlan(client, other, "Other property", nil)
	companyAccessPlan(client, prop, "Archived", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanAllCompanies
		p.ArchivedAt = new(date.Now(client.Context()))
	})
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	staff := client.ActingAs(&owner)
	staff.PutJSON(rateCompanyURL(prop, desk.ID), map[string]any{"company_access": "all", "company_in_portal": false}).
		AssertRedirect(rateCompanyURL(prop, desk.ID))
	staff.PutJSON(rateCompanyURL(prop, portal.ID), map[string]any{"company_access": "all", "company_at_desk": false}).
		AssertRedirect(rateCompanyURL(prop, portal.ID))
	for _, company := range []models.Company{local, international} {
		client.Create(factories.CompanyRatePlan, func(link *models.CompanyRatePlan) {
			link.PropertyID, link.CompanyID, link.RatePlanID = prop.ID, company.ID, selected.ID
		})
	}

	cases := []struct {
		name    string
		company *int64
		channel inventory.CompanyRateChannel
		want    []int64
	}{
		{"walk-in desk", nil, inventory.CompanyRateDesk, []int64{public.ID}},
		{"walk-in portal", nil, inventory.CompanyRatePortal, nil},
		{"local desk", &local.ID, inventory.CompanyRateDesk, []int64{public.ID, desk.ID, selected.ID}},
		{"local portal", &local.ID, inventory.CompanyRatePortal, []int64{portal.ID, selected.ID}},
		{"unlisted local", &unlisted.ID, inventory.CompanyRatePortal, []int64{portal.ID}},
		{"international desk", &international.ID, inventory.CompanyRateDesk, []int64{public.ID, desk.ID}},
		{"international portal", &international.ID, inventory.CompanyRatePortal, nil},
		{"no market", &unset.ID, inventory.CompanyRateDesk, []int64{public.ID, desk.ID}},
		{"suspended", &suspended.ID, inventory.CompanyRateDesk, nil},
		{"foreign", &foreign.ID, inventory.CompanyRateDesk, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertCompanyBookingRateIDs(t, client.Context(), prop.ID, tc.company, tc.channel, tc.want)
		})
	}
}

func assertCompanyBookingRateIDs(t *testing.T, ctx context.Context, propertyID int64, companyID *int64, channel inventory.CompanyRateChannel, want []int64) {
	t.Helper()
	rates, err := inventory.CompanyBookingRatePlans(ctx, propertyID, companyID, channel)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]int64, 0, len(rates))
	for _, rate := range rates {
		got = append(got, rate.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("rate IDs = %v, want %v", got, want)
	}
}

func TestCompanyRatesTabIsReadOnlyAndPropertyScoped(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	viewer := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	denied := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	company := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Market = new(models.CompanyMarketLocal) })
	foreign := client.Create(factories.Company)
	companyAccessPlan(client, prop, "Public", nil)
	rate := companyAccessPlan(client, prop, "Local rates", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanAllCompanies
		p.CompanyMarket = new(models.CompanyMarketLocal)
	})
	companyAccessPlan(client, prop, "International rates", func(p *models.RatePlan) {
		p.CompanyAccess = models.RatePlanAllCompanies
		p.CompanyMarket = new(models.CompanyMarketInternational)
	})
	url := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/rates", prop.Code, company.ID)
	client.Get(url).AssertRedirect("/login")
	client.ActingAs(&denied).Get(url).AssertForbidden()
	client.ActingAs(&viewer).Get(fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/rates", prop.Code, foreign.ID)).AssertNotFound()
	client.ActingAs(&viewer).Get(url).AssertInertia("Finance/CityLedger/Companies/Show").
		AssertProp("tab", "rates").
		AssertProp("company.marketLabel", "Local").
		AssertProp("rates.0.id", rate.ID).
		AssertProp("rates.0.atDesk", true).
		AssertProp("rates.0.inPortal", true).
		AssertProp("rates.0.url", "").
		AssertPropMissing("rates.1")
}
