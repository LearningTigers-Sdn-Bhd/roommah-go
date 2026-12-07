package migrations

import (
	"context"

	"go.laravel.com/db"
)

func enableFolioDiscounts(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table folio_lines drop constraint folio_lines_kind_check;
		alter table folio_lines add constraint folio_lines_kind_check check (kind in ('charge', 'tax', 'payment', 'refund', 'adjustment'));
		insert into role_permissions(role_id, permission)
			select id, 'folio.discount' from roles where default_role in ('owner', 'manager', 'operations', 'finance') on conflict do nothing;
		insert into role_permissions(role_id, permission)
			select id, 'folio.discount-open' from roles where default_role in ('owner', 'manager', 'finance') on conflict do nothing;
	`)
	return err
}
