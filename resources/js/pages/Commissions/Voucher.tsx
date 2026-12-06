import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    type Bank,
    CommissionField,
    FinanceFormErrors,
    formatMoney,
    type Voucher as VoucherData,
    voucherStatuses,
} from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Entry = {
    id: number;
    booking_hold_id: number | null;
    stay_id: number | null;
    service: string | null;
    kind: string;
    due_date: string;
    amount: string;
    reason: string | null;
    reverses_entry_id: number | null;
};
type Props = {
    voucher: VoucherData;
    entries: Entry[];
    bank: Bank;
    property: string;
    currency: string;
    base: string;
    admin: boolean;
    print: boolean;
};

const entryNames: Record<string, string> = {
    commission: 'Commission',
    collected: 'Collected',
    refunded: 'Refund',
    refund_fee: 'Refund fee',
    adjustment: 'Adjustment',
    carried_forward: 'Carry forward',
};

export default function Voucher(props: Props) {
    if (props.print) {
        return (
            <main className="mx-auto grid max-w-4xl gap-6 p-8">
                <Head title={props.voucher.number} />
                <h1 className="text-xl font-semibold">{props.voucher.number}</h1>
                <VoucherDetails {...props} />
                <Button className="w-fit print:hidden" type="button" onClick={() => window.print()}>
                    Print or save PDF
                </Button>
            </main>
        );
    }
    return (
        <AppLayout title={props.voucher.number}>
            <div className="flex flex-wrap gap-4 text-sm">
                <Link href={props.base.slice(0, props.base.lastIndexOf('/'))} className="underline">
                    Payout vouchers
                </Link>
                <a href={`${props.base}?print=1`} className="underline" target="_blank" rel="noreferrer">
                    Print voucher
                </a>
                <a href={`${props.base}?format=pdf`} className="underline">
                    Download PDF
                </a>
            </div>
            <VoucherDetails {...props} />
            {props.admin && <VoucherActions base={props.base} voucher={props.voucher} />}
        </AppLayout>
    );
}

function VoucherDetails({ voucher, bank, property, currency, entries }: Props) {
    return (
        <>
            <dl className="grid gap-3 rounded-lg border bg-card p-4 md:grid-cols-3">
                <div>
                    <dt className="text-sm text-muted-foreground">Property</dt>
                    <dd>{property}</dd>
                </div>
                <div>
                    <dt className="text-sm text-muted-foreground">Period</dt>
                    <dd>
                        {voucher.period_start} – {voucher.period_end}
                    </dd>
                </div>
                <div>
                    <dt className="text-sm text-muted-foreground">Due</dt>
                    <dd>{voucher.due_on}</dd>
                </div>
                <div>
                    <dt className="text-sm text-muted-foreground">Status</dt>
                    <dd>{voucherStatuses[voucher.status]}</dd>
                </div>
                <div>
                    <dt className="text-sm text-muted-foreground">Voucher amount</dt>
                    <dd>{formatMoney(voucher.amount, currency)}</dd>
                </div>
                {bank.last_four && (
                    <div>
                        <dt className="text-sm text-muted-foreground">Bank</dt>
                        <dd>
                            {bank.bank_name} · {bank.beneficiary} · ••••{bank.last_four}
                        </dd>
                    </div>
                )}
                {voucher.paid_on && (
                    <div>
                        <dt className="text-sm text-muted-foreground">Transfer</dt>
                        <dd>
                            {voucher.paid_on} · {voucher.paid_reference}
                        </dd>
                    </div>
                )}
            </dl>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Due date</TableHead>
                        <TableHead>Booking</TableHead>
                        <TableHead>Entry</TableHead>
                        <TableHead className="text-right">Amount</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {entries.map((entry) => (
                        <TableRow key={entry.id}>
                            <TableCell>{entry.due_date}</TableCell>
                            <TableCell>{entry.booking_hold_id ?? entry.stay_id ?? '—'}</TableCell>
                            <TableCell>
                                {entry.reverses_entry_id ? 'Reversal · ' : ''}
                                {entryNames[entry.kind]}
                                {entry.reason && ` · ${entry.reason}`}
                            </TableCell>
                            <TableCell className="text-right tabular-nums">
                                {formatMoney(entry.amount, currency)}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </>
    );
}

function VoucherActions({ base, voucher }: { base: string; voucher: VoucherData }) {
    const payoutAccount = usePage().flash.payoutAccount;
    const [key, setKey] = useState(() => globalThis.crypto?.randomUUID?.() ?? String(Date.now()));
    if (voucher.status === 'draft') {
        return (
            <div className="grid gap-4">
                <Form action={`${base}/approvals`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <Button disabled={processing} type="submit">
                                Approve voucher
                            </Button>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
                <Form
                    action={`${base}/adjustments`}
                    method="post"
                    resetOnSuccess
                    onSuccess={() => setKey(globalThis.crypto?.randomUUID?.() ?? String(Date.now()))}
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-wrap items-end gap-3">
                                <input name="idempotency_key" type="hidden" value={key} />
                                <CommissionField
                                    label="Adjustment amount"
                                    name="amount"
                                    type="number"
                                    step="0.01"
                                    required
                                />
                                <CommissionField label="Reason" name="reason" required />
                                <Button disabled={processing} type="submit" variant="outline">
                                    Add adjustment
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            </div>
        );
    }
    if (voucher.status !== 'approved') return null;
    return (
        <div className="grid gap-4">
            {Number(voucher.amount) > 0 && (
                <Form action={`${base}/account-reveals`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <Button disabled={processing} type="submit" variant="outline">
                                Reveal bank account
                            </Button>
                            {typeof payoutAccount === 'string' && <p className="font-mono text-sm">{payoutAccount}</p>}
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
            <Form action={`${base}/transfers`} method="post">
                {({ errors, processing }) => (
                    <>
                        <div className="flex flex-wrap items-end gap-3">
                            <CommissionField label="Transfer date" name="paid_on" type="date" required />
                            <CommissionField label="Bank reference" name="reference" required />
                            <Button disabled={processing} type="submit">
                                Mark as paid
                            </Button>
                        </div>
                        <FinanceFormErrors errors={errors} />
                    </>
                )}
            </Form>
        </div>
    );
}
