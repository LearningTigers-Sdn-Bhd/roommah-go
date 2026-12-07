package migrations

import (
	"context"

	"go.laravel.com/db"
)

// backfillTaxCodeLinks keeps today's charges taxed the same once posting reads tax_transaction_codes:
// a tax with no links gets unit revenue, and a percent tax also gets every other charge code.
// Flat taxes (tourism tax) stay on unit revenue only, which is the fix.
func backfillTaxCodeLinks(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		insert into tax_transaction_codes (tax_id, transaction_code_id)
			select t.id, c.id from taxes t join transaction_codes c on c.property_id = t.property_id
			where c.system_key in ('unit_revenue', 'no_show_revenue', 'cancellation_revenue', 'late_checkout_revenue', 'early_departure_revenue')
			and not exists (select 1 from tax_transaction_codes l where l.tax_id = t.id)
		on conflict do nothing;
		insert into tax_transaction_codes (tax_id, transaction_code_id)
			select t.id, c.id from taxes t join transaction_codes c on c.property_id = t.property_id
			where t.rate_type = 'percent' and c.kind = 'charge'
		on conflict do nothing;
	`)
	return err
}
