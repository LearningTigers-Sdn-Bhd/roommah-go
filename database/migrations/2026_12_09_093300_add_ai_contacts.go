package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addAIContacts(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table ai_contacts (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			channel varchar(16) not null check (channel in ('whatsapp', 'instagram', 'messenger', 'telegram', 'other')),
			external_ref_hash char(64) not null,
			name varchar(100),
			phone_encrypted text,
			guest_id bigint,
			first_seen_at timestamptz not null,
			last_seen_at timestamptz not null,
			unique (property_id, id),
			unique (property_id, external_ref_hash)
		);
		create index ai_contacts_recent_idx on ai_contacts (property_id, last_seen_at desc, id desc);
		create index ai_contacts_guest_idx on ai_contacts (property_id, guest_id) where guest_id is not null;
		alter table ai_contacts add foreign key (property_id, guest_id) references guests(property_id, id);
		alter table ai_connections add unique (property_id, id);
		alter table ai_threads
			add column ai_connection_id bigint,
			add column booking_client_id bigint references booking_clients(id),
			add column ai_contact_id bigint,
			add column external_ref_hash char(64),
			add foreign key (property_id, ai_connection_id) references ai_connections(property_id, id),
			add foreign key (property_id, ai_contact_id) references ai_contacts(property_id, id);
		create index ai_threads_external_idx on ai_threads (property_id, ai_connection_id, external_ref_hash, last_message_at desc)
			where place = 'api';
		create index ai_threads_contact_idx on ai_threads (property_id, ai_contact_id, last_message_at desc);
	`)
	return err
}
