package einvoice_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/actions/einvoice"
	"app/database/factories"
	"app/features"
	"app/jobs"
)

func TestConciergeEInvoiceUsesGuestBuyerForClosedRM350Sale(t *testing.T) {
	f := invoiceSetup(t)
	queued := queuetest.New(f.Client)
	ctx := f.Client.Context()
	link, _ := urls.TemporarySignedRoute(ctx, "guest.concierge.e-invoice.show", core.GuestLinkLifetime, "code", f.Property.Code, "stay", f.Stay.ID)
	page, _ := core.BuildGuestConciergeURL(ctx, &f.Property, f.Stay.ID)
	f.Client.Get(page).AssertInertia("Guest/Concierge").AssertProp("actions.invoiceUrl", link)
	f.Client.Get(link).AssertInertia("Guest/EInvoice").AssertProp("state.canRequest", true).
		AssertDontSee("800101135555").AssertDontSee("IG12345678901")
	body := url.Values{
		"name": {"Aisha Rahman"}, "id_type": {"NRIC"}, "id_value": {"900101-12-5555"}, "tin": {"IG1234567890"},
		"city": {"Kuala Lumpur"}, "state_code": {"14"}, "country_code": {"MY"}, "email": {"aisha@example.my"},
	}
	f.Client.Post(fmt.Sprintf("/guest/%s/stays/%d/e-invoice", f.Property.Code, f.Stay.ID), body).AssertForbidden()
	foreign := f.Client.Create(factories.Property)
	cross, _ := urls.TemporarySignedRoute(ctx, "guest.concierge.e-invoice.show", core.GuestLinkLifetime, "code", foreign.Code, "stay", f.Stay.ID)
	f.Client.Post(cross, body).AssertNotFound()
	f.Client.From(link).Post(link, nil).AssertInvalid("name")

	f.Folio.ClosedAt = new(today.AddDate(0, -1, 0))
	if err := model.Save(ctx, &f.Folio); err != nil {
		t.Fatal(err)
	}
	f.Client.From(link).Post(link, body).AssertInvalid("einvoice")
	f.Folio.ClosedAt = &today
	if err := model.Save(ctx, &f.Folio); err != nil {
		t.Fatal(err)
	}
	if err := feature.For(&f.Property).Deactivate(ctx, features.EInvoicing); err != nil {
		t.Fatal(err)
	}
	f.Client.Get(link).AssertNotFound()
	f.Client.From(link).Post(link, body).AssertInvalid("einvoice")
	if err := feature.For(&f.Property).Activate(ctx, features.EInvoicing); err != nil {
		t.Fatal(err)
	}

	f.Client.Post(link, body).AssertRedirect(mustPath(t, link))
	f.Client.Post(link, body).AssertRedirect(mustPath(t, link))
	row, err := einvoice.ByFolio(ctx, f.Property.ID, f.Folio.ID)
	if err != nil || !row.RequestedByGuest || !row.Total.Equal(numeric.FromInt(350)) || row.BuyerName != "Aisha Rahman" {
		t.Fatalf("unexpected guest invoice: %+v (error %v)", row, err)
	}
	f.Client.AssertDatabaseCount("e_invoice_submissions", 1)
	queued.AssertPushed(func(j queuetest.Job[jobs.ProcessEInvoice]) bool { return j.Job.ID == row.ID })
	f.Client.Get(link).AssertInertia("Guest/EInvoice").AssertProp("state.canRequest", false).
		AssertDontSee("900101-12-5555")
}

func mustPath(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	return u.RequestURI()
}
