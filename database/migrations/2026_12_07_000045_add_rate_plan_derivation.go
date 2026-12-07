package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addRatePlanDerivation(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table rate_plans add column parent_rate_plan_id bigint;
		alter table rate_plans add column derivation varchar(12);
		alter table rate_plans add column derivation_value numeric(12,2);
		alter table rate_plans add constraint rate_plan_identity unique (property_id, id);
		alter table rate_plans add constraint rate_plan_parent_property foreign key (property_id, parent_rate_plan_id)
			references rate_plans (property_id, id) on delete restrict;
		alter table rate_plans add constraint rate_plan_derivation_complete check (
			(parent_rate_plan_id is null and derivation is null and derivation_value is null)
			or (parent_rate_plan_id is not null and id <> parent_rate_plan_id and derivation is not null
				and derivation_value is not null and (derivation = 'amount' or (derivation = 'percent' and derivation_value > -100)))
		);
		create index rate_plan_followers on rate_plans (property_id, parent_rate_plan_id) where parent_rate_plan_id is not null;
	`)
	return err
}
