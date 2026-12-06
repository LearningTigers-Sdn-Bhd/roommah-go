package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addFreeStays(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table unit_owners add constraint unit_owners_property_key unique (property_id,id);
		alter table stays add constraint stays_property_key unique (property_id,id);
		alter table stays add column free_stay_kind varchar(20) not null default 'standard',
			add column owner_use_owner_id bigint,
			add constraint stays_free_kind check (free_stay_kind in ('standard','complimentary','owner_use')),
			add constraint stays_owner_use_owner check ((free_stay_kind='owner_use')=(owner_use_owner_id is not null)),
			add constraint stays_owner_use_scope foreign key (property_id,owner_use_owner_id) references unit_owners(property_id,id);
		update stays s set free_stay_kind='complimentary' from rate_plans p
			where s.rate_plan_id=p.id and s.property_id=p.property_id and p.is_complimentary;
		create index stays_free_stay_by_unit on stays(property_id,unit_id,arrival_date,departure_date)
			where free_stay_kind<>'standard';
		alter table property_costs add column stay_id bigint,
			add constraint costs_stay_scope foreign key (property_id,stay_id) references stays(property_id,id),
			add constraint costs_stay_once check (stay_id is null or
				(scope='chosen_units' and recurrence='once' and category in ('cleaning','supplies')));
		create index property_costs_stay on property_costs(property_id,stay_id) where stay_id is not null;
		alter table daily_statistics add column units_occupied integer, add column units_blocked_free integer;
	`)
	return err
}
