package cityledger_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func (f arFixture) paymentMethod(t *testing.T, kind models.PaymentMethodType, active, reference bool) models.PaymentMethodConfig {
	t.Helper()
	code := models.TransactionCode{
		PropertyID: f.prop.ID, Code: fmt.Sprintf("AR-%s-%t-%t", kind, active, reference),
		Name: string(kind), Kind: models.TransactionPayment, Category: kind.Category(),
	}
	mustArCreate(t, f.client, &code)
	method := models.PaymentMethodConfig{
		PropertyID: f.prop.ID, TransactionCodeID: code.ID, Name: "Bank transfer", Type: kind,
		Active: active, RequiresReference: reference,
	}
	mustArCreate(t, f.client, &method)
	if !active {
		f.exec(t, "update payment_methods set active = false where id = ?", method.ID)
	}
	return method
}

func (f arFixture) recordAr(t *testing.T, input ledger.ArPaymentInput) ledger.ArPaymentResult {
	t.Helper()
	result, err := ledger.RecordArPayment(f.client.Context(), &f.prop, &f.actor, f.company.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func (f arFixture) arInvoice(t *testing.T, amount, dueOn string, edits ...func(*models.ArInvoice)) models.ArInvoice {
	t.Helper()
	return f.client.Create(factories.ArInvoice, func(invoice *models.ArInvoice) {
		invoice.PropertyID, invoice.CompanyID, invoice.CreatedBy = f.prop.ID, f.company.ID, f.actor.ID
		invoice.Amount = numeric.MustParse(amount)
		if dueOn != "" {
			d, err := date.Parse(dueOn)
			if err != nil {
				t.Fatal(err)
			}
			invoice.DueOn = &d
		}
		for _, edit := range edits {
			edit(invoice)
		}
	})
}

func assertUnallocated(t *testing.T, ctx context.Context, payment models.ArPayment, want string) {
	t.Helper()
	balance, err := ledger.ArPaymentUnallocated(ctx, payment)
	if err != nil || balance.Round(2).String() != want {
		t.Fatalf("unallocated = %s, %v, want %s", balance, err, want)
	}
}

func (f arFixture) assertCompanyArBalance(t *testing.T, want string) {
	t.Helper()
	balance, err := ledger.CompanyArBalance(f.client.Context(), f.prop.ID, f.company.ID)
	if err != nil || balance.Round(2).String() != want {
		t.Fatalf("company AR balance = %s, %v, want %s", balance, err, want)
	}
}

func (f arFixture) assertArPaymentEvents(t *testing.T, event string, want int) {
	t.Helper()
	count, err := db.SelectOne[int](f.client.Context(), `select count(*) from activity_logs
		where property_id = ? and subject_type = 'company' and subject_id = ? and event = ?`, f.prop.ID, f.company.ID, event)
	if err != nil || count != want {
		t.Fatalf("company activity %q = %d, %v, want %d", event, count, err, want)
	}
}

func (f arFixture) paymentsURL(companyID int64) string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/payments", f.prop.Code, companyID)
}
