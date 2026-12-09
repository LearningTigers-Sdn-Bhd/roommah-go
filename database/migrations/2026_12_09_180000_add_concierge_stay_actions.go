package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addConciergeStayActions(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		alter table property_concierge_settings
			add column refund_requests_enabled boolean not null default false,
			add column test_payments_enabled boolean not null default false,
			add column security_deposit_amount numeric(12,2) not null default 0 check (security_deposit_amount >= 0);
		alter table guest_requests drop constraint guest_requests_type_check;
		alter table guest_requests add constraint guest_requests_type_check
			check (type in ('housekeeping','maintenance','complaint','other','check_out','refund'));
		alter table gateway_payments add column stay_payment_purpose varchar(24)
			check (stay_payment_purpose in ('advance','settlement'));
		alter table e_invoice_submissions add column requested_by_guest boolean not null default false;
	`)
	return err
}
