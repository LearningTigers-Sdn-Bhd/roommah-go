package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createRegistrationCardsTables(ctx context.Context) error {
	stmts := []string{
		`create table registration_card_terms (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			locale varchar(10) not null default 'en',
			version integer not null default 1,
			title varchar(200) not null,
			body text not null,
			is_active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index registration_card_terms_property_active_idx on registration_card_terms (property_id, is_active)`,
		`create table registration_card_term_items (
			id bigserial primary key,
			terms_id bigint not null references registration_card_terms(id) on delete cascade,
			position integer not null default 0,
			label varchar(300) not null
		)`,
		`create index registration_card_term_items_terms_idx on registration_card_term_items (terms_id, position)`,
		`create table registration_cards (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			stay_id bigint not null references stays(id) on delete cascade,
			guest_id bigint not null references guests(id) on delete restrict,
			number varchar(40) not null,
			status varchar(16) not null default 'draft' check (status in ('draft', 'signed', 'void')),
			identity_document_id bigint references guest_identity_documents(id) on delete set null,
			terms_id bigint references registration_card_terms(id) on delete restrict,
			vehicle_plate varchar(40),
			expected_arrival_time varchar(16),
			remarks varchar(500),
			marketing_consent boolean not null default false,
			signer_name varchar(200),
			signed_at timestamptz,
			signature_path varchar(255),
			void_reason varchar(500),
			voided_at timestamptz,
			voided_by bigint references users(id) on delete set null,
			snapshot jsonb,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index registration_cards_property_stay_idx on registration_cards (property_id, stay_id)`,
		`create unique index registration_cards_active_stay_guest_uidx
			on registration_cards (stay_id, guest_id)
			where status <> 'void'`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return backfillDefaultRegistrationTerms(ctx)
}

func backfillDefaultRegistrationTerms(ctx context.Context) error {
	stmts := []string{
		`insert into registration_card_terms (property_id, locale, version, title, body, is_active, created_at, updated_at)
			select p.id, 'en', 1, 'House rules and stay terms',
				'Please respect quiet hours after 10:00 PM, keep the unit smoke-free, and report any damage promptly.',
				true, now(), now()
			from properties p
			where not exists (select 1 from registration_card_terms t where t.property_id = p.id)`,
		`insert into registration_card_term_items (terms_id, position, label)
			select t.id, item.pos, item.label
			from registration_card_terms t
			cross join (values
				(1, 'I confirm my guest and identity details are accurate.'),
				(2, 'I agree to follow the house rules and quiet hours.'),
				(3, 'I accept responsibility for the unit during my stay.')
			) as item(pos, label)
			where not exists (select 1 from registration_card_term_items ti where ti.terms_id = t.id)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
