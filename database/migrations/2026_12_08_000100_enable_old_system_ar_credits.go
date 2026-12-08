package migrations

import (
	"context"

	"go.laravel.com/db"
)

func enableOldSystemArCredits(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table payment_methods drop constraint payment_methods_type_check;
		alter table payment_methods add constraint payment_methods_type_check
			check (type in ('cash', 'card', 'bank_transfer', 'e_wallet', 'ota_collected', 'direct_bill', 'old_system'));

		insert into transaction_codes (property_id, system_key, code, name, kind, category, is_system, active, created_at, updated_at)
		select p.id, 'old_system_payment', available.code,
			'Old system', 'payment', 'other', true, true, now(), now()
		from properties p cross join lateral (
			select candidate.code
			from generate_series(0, (select count(*) from transaction_codes where property_id = p.id and code like 'OLD_SYSTEM%')) as suffix(n)
			cross join lateral (select case when n = 0 then 'OLD_SYSTEM' else 'OLD_SYSTEM_' || n end as code) candidate
			where not exists (select 1 from transaction_codes where property_id = p.id and code = candidate.code)
			order by n
			limit 1
		) available
		on conflict (property_id, system_key) where system_key is not null do nothing;

		insert into payment_methods (property_id, transaction_code_id, name, type, requires_reference, position, active, created_at, updated_at)
		select property_id, id, name, 'old_system', true, 7, false, now(), now()
		from transaction_codes where system_key = 'old_system_payment'
		on conflict (transaction_code_id) do nothing;
	`)
	return err
}
