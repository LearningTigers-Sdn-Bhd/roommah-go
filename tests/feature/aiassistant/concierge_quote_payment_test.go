package aiassistant_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/numeric"

	"app/actions/guestapp"
	"app/database/factories"
	"app/integrations/curlec"
	"app/models"
	"app/services"
	"app/tests/fixtures"
)

func TestConciergeQuoteCollectsRoomTaxAndDepositUpFront(t *testing.T) {
	f, quote, link, _ := sentConciergeQuote(t)
	ctx := f.client.Context()
	tax := f.client.Create(factories.Tax.For("property", f.prop), func(tax *models.Tax) {
		tax.Name, tax.Code = "Tourism tax", "TTX"
		tax.CollectAtCheckIn, tax.ForeignGuestsOnly = true, false
		tax.RateType, tax.Rate = models.TaxRatePercent, numeric.FromInt(8)
	})
	fixtures.LinkTax(t, f.client, f.prop.ID, tax.ID, "unit_revenue")
	if _, err := guestapp.SaveConciergeSettings(ctx, &f.prop, &f.owner, guestapp.ConciergeSettingsInput{
		SecurityDepositAmount: new(numeric.FromInt(100)), TestPaymentsEnabled: new(true),
	}); err != nil {
		t.Fatal(err)
	}
	svc := services.From(ctx)
	svc.CurlecTestKeyID, svc.CurlecTestKeySecret, svc.CurlecTestWebhookSecret = "test-key", "test-secret", "test-webhook"
	svc.Curlec = curlec.NewHTTPGateway("https://curlec.fake.test", svc.CurlecTestKeyID, svc.CurlecTestKeySecret)
	f.http.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_quote_38080", "amount": 38080, "currency": "MYR",
	}))
	page := f.client.Get(link).AssertInertia("Guest/ConciergeQuote").
		AssertProp("quotedTotal", "260.00").AssertProp("quote.total", "280.80").
		AssertProp("quote.security_deposit", "100.00").AssertProp("quote.due_now", "380.80").
		AssertProp("quote.tax_at_property", "0.00")
	api := "/api/concierge/" + f.prop.Code + "/quotes/" + quote.Token
	body := map[string]any{
		"guest":         map[string]string{"name": "Aisha Rahman", "email": "aisha@example.test", "phone": "+60123456789", "nationality": "MY"},
		"quote_version": page.Prop[string]("quote.quote_version"),
	}
	held := f.client.PostJSON(api+"/holds", body).AssertCreated().AssertJSONPath("hold.due_now", "380.80")
	hold := api + "/holds/" + held.JSON[struct {
		Token string `json:"token"`
	}]().Token
	f.client.PostJSON(hold+"/payment", body).AssertOK().AssertJSONPath("amount_sen", 38080)
	foreign := f.client.Create(factories.Property)
	f.client.Get("/stay/" + foreign.Code + "/quote/" + quote.Token).AssertNotFound()
	f.client.NewBrowser().Get(link).AssertInertia("Guest/ConciergeQuote").AssertPropMissing("checkout")
}
