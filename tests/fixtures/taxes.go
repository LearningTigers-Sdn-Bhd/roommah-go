package fixtures

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// taxCodes are the system codes a fixture tax can apply to, with their code and category.
var taxCodes = map[string][2]string{
	"unit_revenue":            {"UNIT", "unit"},
	"no_show_revenue":         {"NO_SHOW", "unit"},
	"cancellation_revenue":    {"CANCEL", "unit"},
	"late_checkout_revenue":   {"LATE_CHECKOUT", "unit"},
	"early_departure_revenue": {"EARLY_DEPARTURE", "unit"},
	"fee_revenue":             {"FEE", "fee"},
}

// UnitAndFeeCodes are the codes a stay fixture's tax applies to: unit revenue and free-text charges.
var UnitAndFeeCodes = []string{"unit_revenue", "no_show_revenue", "cancellation_revenue", "late_checkout_revenue", "early_departure_revenue", "fee_revenue"}

// LinkTax links a tax to system charge codes, creating the codes a bare factory property lacks.
func LinkTax(t *testing.T, client *laraveltest.Client, propertyID, taxID int64, keys ...string) {
	t.Helper()
	if err := linkTax(client.Context(), propertyID, taxID, keys); err != nil {
		t.Fatal(err)
	}
}

func linkTax(ctx context.Context, propertyID, taxID int64, keys []string) error {
	for _, key := range keys {
		code := taxCodes[key]
		if _, err := db.Exec(ctx, `insert into transaction_codes (property_id, system_key, code, name, kind, category, is_system, active, created_at, updated_at)
			values (?, ?, ?, ?, 'charge', ?, true, true, now(), now()) on conflict do nothing`, propertyID, key, code[0], code[0], code[1]); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `insert into tax_transaction_codes (tax_id, transaction_code_id)
			select ?, id from transaction_codes where property_id = ? and system_key = ? on conflict do nothing`, taxID, propertyID, key); err != nil {
			return err
		}
	}
	return nil
}

// LinkTaxToCode links a tax to one transaction code, such as a charge item's.
func LinkTaxToCode(t *testing.T, client *laraveltest.Client, taxID, codeID int64) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "insert into tax_transaction_codes (tax_id, transaction_code_id) values (?, ?) on conflict do nothing", taxID, codeID); err != nil {
		t.Fatal(err)
	}
}
