package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func createCommissions(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, commissionTables); err != nil {
		return err
	}
	if _, err := db.Unprepared(ctx, commissionProtections); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
        insert into role_permissions (role_id, permission)
        select id, ? from roles where default_role = ?
        on conflict (role_id, permission) do nothing
    `, models.PermPayoutsView, models.RoleOwner)
	return err
}

const commissionTables = `
    create table commission_rates (
        id bigint generated always as identity primary key,
        service text not null check (service in ('booking_engine','channel_manager')),
        effective_from date not null,
        rate numeric(5,2) not null check (rate between 0 and 100),
        created_by bigint references users (id),
        unique (service, effective_from)
    );
    insert into commission_rates (service, effective_from, rate)
    values ('booking_engine', '2026-01-01', 10), ('channel_manager', '2026-01-01', 3);
    create table property_commission_periods (
        id bigint generated always as identity primary key,
        property_id bigint not null references properties (id),
        service text not null check (service in ('booking_engine','channel_manager')),
        starts_on date not null,
        ends_on date check (ends_on >= starts_on),
        cancelled_at timestamptz,
        created_by bigint references users (id)
    );
    alter table property_commission_periods add constraint property_commission_periods_no_overlap
    exclude using gist (
        property_id with =, service with =, daterange(starts_on, ends_on, '[]') with &&
    ) where (cancelled_at is null);
    create table property_payout_accounts (
        property_id bigint primary key references properties (id),
        bank_name text not null,
        beneficiary text not null,
        encrypted_account text not null,
        last_four text not null
    );
    create table payout_vouchers (
        id bigint generated always as identity primary key,
        property_id bigint not null references properties (id),
        number text not null unique,
        period_start date not null,
        period_end date not null,
        due_on date not null,
        amount numeric(16,2) not null,
        status text not null check (status in ('draft','approved','paid','carried_forward')),
        snapshot jsonb,
        approved_by bigint references users (id),
        approved_at timestamptz,
        paid_by bigint references users (id),
        paid_on date,
        paid_reference text,
        unique (property_id, period_end),
        unique (property_id, id)
    );
    create table commission_entries (
        id bigint generated always as identity primary key,
        property_id bigint not null references properties (id),
        booking_hold_id bigint references booking_holds (id),
        stay_id bigint references stays (id),
        gateway_payment_id bigint references gateway_payments (id),
        gateway_refund_id bigint references gateway_refunds (id),
        service text check (service in ('booking_engine','channel_manager')),
        kind text not null check (kind in ('commission','collected','refunded','refund_fee','carried_forward','adjustment')),
        amount numeric(16,2) not null check (amount <> 0),
        basis numeric(16,2),
        rate numeric(5,2),
        due_date date not null,
        reason text,
        idempotency_key text not null,
        reverses_entry_id bigint unique,
        payout_voucher_id bigint,
        created_at timestamptz not null default now(),
        unique (property_id, id),
        unique (property_id, idempotency_key),
        foreign key (property_id, reverses_entry_id) references commission_entries (property_id, id),
        foreign key (property_id, payout_voucher_id) references payout_vouchers (property_id, id),
        check ((kind = 'commission') = (service is not null and basis is not null and rate is not null)),
        check ((kind in ('refunded','refund_fee')) = (gateway_refund_id is not null)),
        check (kind <> 'collected' or gateway_payment_id is not null),
        check (kind <> 'adjustment' or reason is not null)
    );
    create index commission_entry_due_idx on commission_entries (property_id, due_date) where payout_voucher_id is null;
    create index commission_entry_booking_idx on commission_entries (property_id, booking_hold_id, stay_id, kind);
    create index commission_entry_voucher_idx on commission_entries (property_id, payout_voucher_id);
`

const commissionProtections = `
    create function guard_commission_entry() returns trigger language plpgsql as $$
    begin
        if tg_op = 'UPDATE' and old.payout_voucher_id is null and new.payout_voucher_id is not null
           and (to_jsonb(new) - 'payout_voucher_id') = (to_jsonb(old) - 'payout_voucher_id') then
            return new;
        end if;
        raise exception 'commission entries are immutable';
    end;
    $$;
    create trigger commission_entries_immutable before update or delete on commission_entries
    for each row execute function guard_commission_entry();
    create function guard_payout_voucher() returns trigger language plpgsql as $$
    begin
        if tg_op = 'DELETE' or old.status in ('paid','carried_forward') then
            raise exception 'settled payout vouchers are immutable';
        end if;
        if old.status = 'approved' and (new.status <> 'paid'
            or (to_jsonb(new) - array['status','paid_by','paid_on','paid_reference'])
                <> (to_jsonb(old) - array['status','paid_by','paid_on','paid_reference'])) then
            raise exception 'only a transfer can be recorded on an approved voucher';
        end if;
        return new;
    end;
    $$;
    create trigger payout_vouchers_immutable before update or delete on payout_vouchers
    for each row execute function guard_payout_voucher();
`
