package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createOnboardingChannelPlans(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table property_onboarding_channels (
			property_id bigint not null references properties(id) on delete cascade,
			channel_code varchar(40) not null,
			selected boolean not null,
			primary key (property_id, channel_code)
		)
	`)
	return err
}
