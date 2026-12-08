package inventory_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestRatePlanCompanySettings(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	plan := companyAccessPlan(client, prop, "Negotiated nightly", nil)
	url := rateCompanyURL(prop, plan.ID)
	client.Get(url).AssertRedirect("/login")
	staff := client.ActingAs(&owner)
	staff.Get(url).AssertInertia("Rates/Companies").
		AssertProp("companyAccess", "everyone").
		AssertProp("companyAtDesk", true).
		AssertProp("companyInPortal", true)

	staff.PutJSON(url, map[string]any{"company_access": "public"}).AssertInvalid("company_access")
	staff.PutJSON(url, map[string]any{"company_access": "selected", "company_market": "regional"}).AssertInvalid("company_market")
	staff.PutJSON(url, map[string]any{"company_access": "all", "company_at_desk": false, "company_in_portal": false}).
		AssertInvalid("company_at_desk")
	staff.PutJSON(url, map[string]any{"company_access": "all", "company_market": "local", "company_at_desk": false}).
		AssertRedirect(url)
	staff.PutJSON(url, map[string]any{"company_access": "selected"}).AssertRedirect(url)
	staff.PutJSON(url, map[string]any{"company_access": "selected"}).AssertRedirect(url)
	client.AssertDatabaseHas("rate_plans", db.Values{
		"id": plan.ID, "company_access": "selected", "company_market": "local", "company_at_desk": false, "company_in_portal": true,
	})
	client.AssertDatabaseCount("activity_logs", 2)

	staff.PutJSON(url, map[string]any{"company_access": "selected", "company_market": nil}).AssertRedirect(url)
	client.AssertDatabaseHas("rate_plans", db.Values{"id": plan.ID, "company_market": nil})
	staff.PutJSON(url, map[string]any{"company_access": "selected", "company_market": "international"}).AssertRedirect(url)
	staff.PutJSON(url, map[string]any{"company_access": "everyone"}).AssertRedirect(url)
	client.AssertDatabaseHas("rate_plans", db.Values{
		"id": plan.ID, "company_access": "everyone", "company_market": nil, "company_at_desk": false,
	})
}

func TestRatePlanCompanyLinks(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	plan := companyAccessPlan(client, prop, "Agent nightly", nil)
	company := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Name = "Agent A" })
	another := client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Name = "Agent B" })
	foreign := client.Create(factories.Company)
	suspended := client.Create(factories.Company.For("property", prop), func(c *models.Company) {
		c.Status = models.CompanySuspended
	})
	url := rateCompanyURL(prop, plan.ID)
	linkURL := url + "/" + fixtures.Itoa(company.ID)
	staff := client.ActingAs(&owner)
	staff.PostJSON(url, companyIDs(company.ID)).AssertInvalid("company_access")
	staff.PutJSON(url, map[string]any{"company_access": "selected"}).AssertRedirect(url)
	staff.PostJSON(url, companyIDs(another.ID, foreign.ID)).AssertInvalid("company_ids")
	staff.PostJSON(url, companyIDs(suspended.ID)).AssertInvalid("company_ids")
	client.AssertDatabaseCount("company_rate_plans", 0)

	staff.PostJSON(url, companyIDs(company.ID, company.ID)).AssertRedirect(url)
	client.AssertDatabaseHas("company_rate_plans", db.Values{
		"rate_plan_id": plan.ID, "company_id": company.ID, "at_desk": true, "in_portal": true,
	})
	staff.Get(url).AssertInertia("Rates/Companies").
		AssertProp("canManageLinks", true).
		AssertProp("companies.0.id", company.ID).
		AssertProp("companies.0.linked", true).
		AssertProp("companies.0.atDesk", true).
		AssertProp("companies.1.id", another.ID).
		AssertProp("companies.1.linked", false)
	staff.PutJSON(linkURL, map[string]bool{"at_desk": false, "in_portal": false}).AssertInvalid("at_desk")
	staff.PutJSON(linkURL, map[string]bool{"at_desk": false, "in_portal": true}).AssertRedirect(url)
	staff.PostJSON(url, companyIDs(company.ID)).AssertRedirect(url)
	staff.PutJSON(url, map[string]any{"company_access": "everyone"}).AssertRedirect(url)
	staff.PutJSON(url, map[string]any{"company_access": "selected"}).AssertRedirect(url)
	client.AssertDatabaseHas("company_rate_plans", db.Values{
		"rate_plan_id": plan.ID, "company_id": company.ID, "at_desk": false, "in_portal": true,
	})
	staff.Delete(linkURL).AssertRedirect(url)
	staff.Delete(linkURL).AssertNotFound()
	client.AssertDatabaseCount("company_rate_plans", 0)
}

func TestRatePlanCompanyPermissionsAndArchivedPlans(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	reader := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	company := client.Create(factories.Company.For("property", prop))
	foreign := companyAccessPlan(client, other, "Foreign", nil)
	archived := companyAccessPlan(client, prop, "Archived", func(plan *models.RatePlan) {
		plan.ArchivedAt = new(date.Now(client.Context()))
	})
	url := rateCompanyURL(prop, archived.ID)
	client.ActingAs(&reader).Get(url).AssertForbidden()
	client.ActingAs(&reader).PostJSON(url, companyIDs(company.ID)).AssertForbidden()
	staff := client.ActingAs(&owner)
	staff.Get(rateCompanyURL(prop, foreign.ID)).AssertNotFound()
	staff.PutJSON(rateCompanyURL(prop, foreign.ID), map[string]any{"company_access": "selected"}).AssertNotFound()
	staff.Get(url).AssertInertia("Rates/Companies").AssertProp("archived", true)
	staff.PutJSON(url, map[string]any{"company_access": "selected"}).AssertInvalid("company_access")
	staff.PostJSON(url, companyIDs(company.ID)).AssertInvalid("company_access")
	client.AssertDatabaseCount("company_rate_plans", 0)
}

func rateCompanyURL(prop models.Property, planID int64) string {
	return fmt.Sprintf("/p/%s/rates/plans/%d/companies", prop.Code, planID)
}

func companyIDs(ids ...int64) map[string][]int64 {
	return map[string][]int64{"company_ids": ids}
}

func companyAccessPlan(client *laraveltest.Client, prop models.Property, name string, change func(*models.RatePlan)) models.RatePlan {
	unit := client.Create(factories.UnitType.For("property", prop))
	return client.Create(factories.RatePlan.For("property", prop).For("unit_type", unit), func(plan *models.RatePlan) {
		plan.Name = name
		if change != nil {
			change(plan)
		}
	})
}
