package migrations

import (
	"context"

	"go.laravel.com/db"
)

func enableArrivalImport(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table property_settings add column migration_window_days int not null default 60 check (migration_window_days between 0 and 365);
		alter table payments drop constraint payments_method_check, drop constraint payments_refund_receipt_check;
		alter table payments add constraint payments_method_check
			check (method in ('cash', 'card', 'bank_transfer', 'e_wallet', 'online', 'ota_collected', 'old_system'));
		alter table payments add constraint payments_refund_receipt_check check (
			(refund_of_id is null and refund_number is null and ((method = 'old_system') = (receipt_number is null)))
			or (refund_of_id is not null and receipt_number is null and refund_number is not null));
		insert into role_permissions(role_id, permission)
			select id, 'folio.manual' from roles where default_role in ('owner', 'manager', 'finance') on conflict do nothing;
	`)
	return err
}
