package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCompanyBillingSync(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
  alter table accounting_connections
   add column push_company_billing boolean not null default false,
   add column company_billing_since date,
   add check (not push_company_billing or (enabled and company_billing_since is not null));

  create table accounting_customers (
   id bigint generated always as identity primary key,
   property_id bigint not null references properties(id),
   company_id bigint not null,
   provider varchar(20) not null default 'bukku',
   company_digest text not null,
   external_id varchar(120),
   sent_at timestamptz,
   created_at timestamptz not null default now(),
   updated_at timestamptz not null default now(),
   foreign key (property_id, company_id) references companies(property_id, id),
   unique (company_id, provider)
  );

  create table accounting_documents (
   id bigint generated always as identity primary key,
   property_id bigint not null references properties(id),
   ar_invoice_id bigint,
   ar_payment_id bigint,
   provider varchar(20) not null default 'bukku',
   kind varchar(20) not null check (kind in ('invoice', 'credit_note', 'receipt')),
   status varchar(20) not null check (status in ('pending', 'pushed', 'failed', 'voided')),
   idempotency_key text not null,
   company_digest text,
   external_id varchar(120),
   external_type varchar(40),
   payload_hash varchar(64),
   error text,
   attempts int not null default 0,
   sent_at timestamptz,
   pushed_at timestamptz,
   void_requested_at timestamptz,
   voided_at timestamptz,
   created_at timestamptz not null default now(),
   updated_at timestamptz not null default now(),
   foreign key (property_id, ar_invoice_id) references ar_invoices(property_id, id),
   foreign key (property_id, ar_payment_id) references ar_payments(property_id, id),
   check ((ar_invoice_id is not null) <> (ar_payment_id is not null)),
   check ((kind = 'receipt') = (ar_payment_id is not null)),
   unique (property_id, provider, idempotency_key)
  );
  create unique index accounting_documents_invoice_unique on accounting_documents(ar_invoice_id, provider) where ar_invoice_id is not null;
  create unique index accounting_documents_payment_unique on accounting_documents(ar_payment_id, provider) where ar_payment_id is not null;
  create index accounting_document_history on accounting_documents(property_id, provider, id desc);
 `)
	return err
}
