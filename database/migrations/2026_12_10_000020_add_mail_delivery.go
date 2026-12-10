package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addMailDelivery(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table mail_logs add column delivery_ref uuid not null default gen_random_uuid();
		create unique index mail_logs_delivery_ref_unique on mail_logs (delivery_ref);
		alter table mail_logs drop constraint mail_logs_status_check;
		alter table mail_logs add constraint mail_logs_status_check check (status in
			('queued', 'sent', 'delivered', 'bounced', 'complained', 'failed', 'suppressed'));
	`)
	return err
}
