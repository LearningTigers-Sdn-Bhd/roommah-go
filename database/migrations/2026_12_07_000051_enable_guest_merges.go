package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func enableGuestMerges(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, `
		alter table guests alter column name_key type varchar(255), add unique(property_id, id), add column merged_into_id bigint,
			add constraint guests_merged_property_fk foreign key (property_id, merged_into_id) references guests(property_id, id),
			add check (merged_into_id is null or merged_into_id <> id);
		create index guests_match_name on guests(property_id, name_key) where merged_into_id is null and anonymized_at is null;
		create index guests_match_email on guests(property_id, lower(btrim(email))) where merged_into_id is null and anonymized_at is null;
		create index guests_match_phone on guests(property_id, regexp_replace(phone, '[^0-9]', '', 'g'))
			where merged_into_id is null and anonymized_at is null;
		insert into role_permissions(role_id, permission)
			select id, 'guests.merge' from roles where default_role in ('owner','manager') on conflict do nothing;
	`); err != nil {
		return err
	}
	return refreshGuestNameKeys(ctx)
}

func refreshGuestNameKeys(ctx context.Context) error {
	type row struct {
		ID         int64
		PropertyID int64
		Name       string
	}
	var lastID int64
	for {
		rows, err := db.Select[row](ctx, "select id, property_id, name from guests where id > ? order by id limit 500", lastID)
		if err != nil || len(rows) == 0 {
			return err
		}
		for _, guest := range rows {
			if _, err := db.Exec(ctx, "update guests set name_key = ? where property_id = ? and id = ?", models.NormalizeGuestName(guest.Name), guest.PropertyID, guest.ID); err != nil {
				return err
			}
			lastID = guest.ID
		}
	}
}
