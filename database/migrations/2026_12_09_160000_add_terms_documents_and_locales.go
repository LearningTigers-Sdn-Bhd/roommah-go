package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTermsDocumentsAndLocales(ctx context.Context) error {
	stmts := []string{
		`create table terms_documents (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			kind varchar(40) not null default 'registration_terms' check (kind in ('registration_terms', 'confirmation_letter')),
			name varchar(120) not null,
			is_default boolean not null default false,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index terms_documents_property_kind_idx on terms_documents (property_id, kind, id)`,
		`create unique index terms_documents_property_kind_default_uidx
			on terms_documents (property_id, kind)
			where is_default = true`,
		`alter table registration_card_terms
			add column terms_document_id bigint references terms_documents(id) on delete cascade,
			add column published_at timestamptz,
			add column published_by bigint references users(id) on delete set null`,
		`insert into terms_documents (property_id, kind, name, is_default, created_at, updated_at)
			select p.id, 'registration_terms', 'Standard', true, now(), now()
			from properties p
			where not exists (
				select 1 from terms_documents d
				where d.property_id = p.id and d.kind = 'registration_terms' and d.is_default = true
			)`,
		`update registration_card_terms t
			set terms_document_id = d.id,
			    published_at = coalesce(t.published_at, t.created_at)
			from terms_documents d
			where d.property_id = t.property_id
			  and d.kind = 'registration_terms'
			  and d.is_default = true
			  and t.terms_document_id is null`,
		`insert into registration_card_terms (property_id, terms_document_id, locale, version, title, body, is_active, published_at, created_at, updated_at)
			select d.property_id, d.id, 'ms', 1, 'Peraturan rumah dan syarat penginapan',
				'Sila hormati waktu senyap selepas 10:00 malam, pastikan unit bebas asap rokok, dan laporkan sebarang kerosakan dengan segera.',
				true, now(), now(), now()
			from terms_documents d
			where d.kind = 'registration_terms' and d.is_default = true
			  and exists (select 1 from registration_card_terms t where t.terms_document_id = d.id and t.locale = 'en')
			  and not exists (select 1 from registration_card_terms t where t.terms_document_id = d.id and t.locale = 'ms')`,
		`insert into registration_card_term_items (terms_id, position, label)
			select t.id, item.pos, item.label
			from registration_card_terms t
			cross join (values
				(1, 'Saya mengesahkan butiran tetamu dan pengenalan diri saya adalah tepat.'),
				(2, 'Saya bersetuju mematuhi peraturan rumah dan waktu senyap.'),
				(3, 'Saya menerima tanggungjawab terhadap unit sepanjang penginapan saya.')
			) as item(pos, label)
			where t.locale = 'ms'
			  and not exists (select 1 from registration_card_term_items ti where ti.terms_id = t.id)`,
		`alter table registration_card_terms alter column terms_document_id set not null`,
		`create unique index registration_card_terms_doc_locale_version_uidx
			on registration_card_terms (terms_document_id, locale, version)`,
		`create index registration_card_terms_doc_locale_idx
			on registration_card_terms (terms_document_id, locale, version desc)`,
		`alter table unit_types
			add column terms_document_id bigint references terms_documents(id) on delete set null`,
		`alter table guests
			add column preferred_locale varchar(10) check (preferred_locale is null or preferred_locale in ('en', 'ms'))`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
