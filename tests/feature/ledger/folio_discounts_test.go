package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type discountQuoteResponse struct {
	Quote struct {
		Lines []struct {
			Share string `json:"share"`
		} `json:"lines"`
		Fingerprint string `json:"fingerprint"`
	} `json:"quote"`
	Refusal string `json:"refusal"`
}

type discountSetup struct {
	client *laraveltest.Client
	f      fixtures.StayFixture
	stay   models.Stay
	base   string
}

func newDiscountSetup(t *testing.T) discountSetup {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	return discountSetup{client.ActingAs(&f.User), f, stay, fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)}
}

func (s discountSetup) charge(t *testing.T, amount, key string) {
	t.Helper()
	s.client.PostJSON(s.base+"/charges", map[string]any{"description": "Extra", "quantity": 1, "unit_amount": amount, "idempotency_key": key}).
		AssertRedirect(s.base + "/folio")
}

func (s discountSetup) discount(t *testing.T, kind models.DiscountType, value string, allowOverride bool) models.Discount {
	t.Helper()
	code := models.TransactionCode{PropertyID: s.f.Prop.ID, Code: "PROMO" + value, Name: "Promo " + value, Kind: models.TransactionAdjustment, Category: models.CatDiscount}
	if err := model.Create(s.client.Context(), &code); err != nil {
		t.Fatal(err)
	}
	return s.client.Create(factories.DiscountFor(code), func(d *models.Discount) {
		d.Type, d.AllowOverride = kind, allowOverride
		if value != "" {
			d.Value = new(numeric.MustParse(value))
		}
	})
}

func (s discountSetup) quote(t *testing.T, discount models.Discount, amount any) discountQuoteResponse {
	t.Helper()
	return s.client.PostJSON(s.base+"/discount-quotes", map[string]any{"discount_id": discount.ID, "amount": amount}).
		AssertOK().JSON[discountQuoteResponse]()
}

func (s discountSetup) apply(t *testing.T, discount models.Discount, amount any) {
	t.Helper()
	quote := s.quote(t, discount, amount)
	s.client.PostJSON(s.base+"/discounts", map[string]any{"discount_id": discount.ID, "amount": amount, "fingerprint": quote.Quote.Fingerprint}).
		AssertRedirect(s.base + "/folio")
}

func (s discountSetup) balance(t *testing.T) string {
	t.Helper()
	total, err := db.SelectOne[numeric.Decimal](s.client.Context(), `select coalesce(sum(l.amount), 0) from folio_lines l
		join folios f on f.id = l.folio_id where f.property_id = ? and f.stay_id = ?`, s.f.Prop.ID, s.stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	return total.Round(2).String()
}

func (s discountSetup) setTaxes(t *testing.T, sql string) {
	t.Helper()
	if _, err := db.Exec(s.client.Context(), sql, s.f.Prop.ID); err != nil {
		t.Fatal(err)
	}
}

func shares(q discountQuoteResponse) []string {
	out := []string{}
	for _, line := range q.Quote.Lines {
		out = append(out, line.Share)
	}
	return out
}

func TestDiscountAmountsSplitLikeTheReference(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set enabled = false where property_id = ?")
	s.charge(t, "100.00", "first")
	s.charge(t, "50.00", "second")
	percent := s.discount(t, models.DiscountPercent, "10.00", false)
	if got := shares(s.quote(t, percent, "1.00")); fmt.Sprint(got) != "[10.00 5.00]" {
		t.Fatalf("percent shares = %v", got)
	}
	open := s.discount(t, models.DiscountOpen, "", true)
	if got := s.quote(t, open, nil).Refusal; got != ledger.ErrDiscountAmountRequired.Error() {
		t.Fatalf("open refusal = %q", got)
	}
	s.charge(t, "150.00", "third")
	if got := shares(s.quote(t, open, "100.00")); fmt.Sprint(got) != "[33.33 16.67 50.00]" {
		t.Fatalf("open shares = %v", got)
	}
	fixed := s.discount(t, models.DiscountFixed, "30.00", false)
	if got := s.quote(t, fixed, "20.00").Refusal; got != ledger.ErrDiscountOverride.Error() {
		t.Fatalf("fixed override refusal = %q", got)
	}
	if got := s.quote(t, open, "400.00").Refusal; got != ledger.ErrDiscountAmountInvalid.Error() {
		t.Fatalf("above subtotal refusal = %q", got)
	}
}

func TestOpenDiscountRemainderGoesToLastCharge(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set enabled = false where property_id = ?")
	for i := range 3 {
		s.charge(t, "100.00", fmt.Sprintf("line-%d", i))
	}
	open := s.discount(t, models.DiscountOpen, "", true)
	s.apply(t, open, "100.00")
	for _, amount := range []string{"-33.33", "-33.34"} {
		s.client.AssertDatabaseHas("folio_lines", db.Values{"kind": "adjustment", "amount": amount, "source_id": open.ID})
	}
	if got := s.balance(t); got != "200.00" {
		t.Fatalf("balance = %s, want 200.00", got)
	}
}

func TestDiscountReducesPercentTaxButNotFlatTax(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set rate = 8, rate_type = 'percent', is_inclusive = false where property_id = ?")
	flat := s.client.Create(factories.Tax.For("property", s.f.Prop), func(tax *models.Tax) {
		tax.Name, tax.RateType, tax.Rate = "Tourism tax", models.TaxRateFlat, numeric.MustParse("10.00")
	})
	fixtures.LinkTax(t, s.client, s.f.Prop.ID, flat.ID, "fee_revenue")
	s.charge(t, "100.00", "room")
	if got := s.balance(t); got != "118.00" {
		t.Fatalf("balance before = %s, want 118.00", got)
	}
	percent := s.discount(t, models.DiscountPercent, "10.00", false)
	s.apply(t, percent, nil)
	line, err := model.Query[models.FolioLine]().WhereEq("kind", "adjustment").WhereEq("source_id", percent.ID).First(s.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if line.Amount.String() != "-10.00" || line.IdempotencyKey != fmt.Sprintf("discount:%d:%d", percent.ID, *line.ParentLineID) {
		t.Fatalf("discount line = %s %s", line.Amount, line.IdempotencyKey)
	}
	s.client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "parent_line_id": line.ID, "amount": "-0.80"})
	s.client.AssertDatabaseCount("folio_lines", 5)
	if got := s.balance(t); got != "107.20" {
		t.Fatalf("balance after = %s, want 107.20", got)
	}
}

func TestDiscountOnInclusiveTaxCharge(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set rate = 6, rate_type = 'percent', is_inclusive = true where property_id = ?")
	s.charge(t, "106.00", "inclusive")
	s.apply(t, s.discount(t, models.DiscountPercent, "50.00", false), nil)
	s.client.AssertDatabaseHas("folio_lines", db.Values{"kind": "adjustment", "amount": "-50.00"})
	s.client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "-3.00"})
	if got := s.balance(t); got != "53.00" {
		t.Fatalf("balance = %s, want 53.00", got)
	}
}

func TestDiscountQuoteChangeSecondApplyAndRemoval(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set rate = 8 where property_id = ?")
	s.charge(t, "100.00", "room")
	percent := s.discount(t, models.DiscountPercent, "10.00", false)
	stale := s.quote(t, percent, nil)
	s.charge(t, "50.00", "late")
	s.client.PostJSON(s.base+"/discounts", map[string]any{"discount_id": percent.ID, "fingerprint": stale.Quote.Fingerprint}).AssertInvalid("discount")
	s.client.AssertDatabaseMissing("folio_lines", db.Values{"kind": "adjustment"})

	s.apply(t, percent, nil)
	if got := s.quote(t, percent, nil).Refusal; got != ledger.ErrDiscountNothingEligible.Error() {
		t.Fatalf("second quote refusal = %q", got)
	}
	line, err := model.Query[models.FolioLine]().WhereEq("kind", "adjustment").OrderBy("id").First(s.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	s.client.Post(fmt.Sprintf("%s/folio-lines/%d/discount-removals", s.base, line.ID), nil).AssertRedirect(s.base + "/folio")
	s.client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": line.ID, "amount": "10.00"})
	s.client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "0.80"})
	s.client.Post(fmt.Sprintf("%s/folio-lines/%d/reversals", s.base, *line.ParentLineID), nil).AssertRedirect(s.base + "/folio")
	if got := s.balance(t); got != "48.60" {
		t.Fatalf("balance = %s, want 48.60", got)
	}
}

func TestDiscountAmountsNeedOpenPermission(t *testing.T) {
	s := newDiscountSetup(t)
	s.setTaxes(t, "update taxes set enabled = false where property_id = ?")
	s.charge(t, "100.00", "room")
	staff := fixtures.CreateStaffWithRole(t, s.client, s.f.Prop, models.RoleOperations)
	operations := s.client.ActingAs(&staff)
	open := s.discount(t, models.DiscountOpen, "", true)
	quote := s.quote(t, open, "20.00")
	operations.PostJSON(s.base+"/discounts", map[string]any{"discount_id": open.ID, "amount": "20.00", "fingerprint": quote.Quote.Fingerprint}).
		AssertInvalid("discount")
	percent := s.discount(t, models.DiscountPercent, "10.00", false)
	quote = s.quote(t, percent, nil)
	operations.PostJSON(s.base+"/discounts", map[string]any{"discount_id": percent.ID, "fingerprint": quote.Quote.Fingerprint}).
		AssertRedirect(s.base + "/folio")
}
