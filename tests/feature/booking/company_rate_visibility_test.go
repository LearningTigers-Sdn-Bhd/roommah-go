package booking_test

import (
	"fmt"
	"net/http"
	"testing"

	"app/tests"
)

func TestPublicBookingHidesCompanyRates(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	availability := fx.base + "/availability?arrival=2026-10-20&departure=2026-10-22&adults=2&children=0"
	client.GetJSON(availability).AssertOK().AssertJSONCount("offers", 1)
	quote := fx.quote(t, client)

	settings := fmt.Sprintf("/p/%s/rates/plans/%d/companies", fx.prop.Code, fx.plan.ID)
	staff := client.ActingAs(&fx.owner)
	staff.PutJSON(settings, map[string]string{"company_access": "all"}).AssertRedirect(settings)
	staff.Get(fx.staff).AssertInertia("Settings/BookingWebsite").AssertProp("plans", []any{})
	staff.PutJSON(fmt.Sprintf("%s/rate-plans/%d", fx.staff, fx.plan.ID), map[string]bool{"bookable_online": true}).
		AssertNotFound()
	client.GetJSON(availability).AssertOK().AssertJSONCount("offers", 0)
	client.PostJSON(fx.base+"/quote", fx.quoteInput()).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "rate_unavailable")
	client.PostJSON(fx.base+"/holds", fx.holdInput(quote)).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "rate_unavailable")
	client.AssertDatabaseCount("booking_holds", 0)

	staff.PutJSON(settings, map[string]string{"company_access": "everyone"}).AssertRedirect(settings)
	client.GetJSON(availability).AssertOK().AssertJSONCount("offers", 1)
}
