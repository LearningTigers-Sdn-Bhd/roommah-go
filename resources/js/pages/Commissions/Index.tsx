import { Form, Link } from '@inertiajs/react';

import {
    type Bank,
    CommissionField,
    FinanceFormErrors,
    FinanceSelect,
    formatMoney,
    ServiceOptions,
    type Voucher,
} from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type BookingRow = {
    property_code: string;
    reference: string;
    booking_hold_id: number | null;
    stay_id: number | null;
    collected: string;
    refunded: string;
    fees: string;
    booking_fee: string;
    channel_fee: string;
    total: string;
    outstanding: string;
};

type Filters = { from: string; to: string; service: string; property: string };
type Summary = { next_amount: string; next_date: string; last_paid: Voucher | null };
type Props = {
    base: string;
    admin: boolean;
    rows: BookingRow[] | null;
    filter: Filters;
    summary?: Summary;
    bank?: Bank;
    currency?: string;
    page: number;
    hasNext: boolean;
    canChangeBank?: boolean;
};

const moneyColumns = [
    ['collected', 'Collected'],
    ['refunded', 'Refunded'],
    ['fees', 'Refund fees'],
    ['booking_fee', 'Booking commission'],
    ['channel_fee', 'Channel commission'],
    ['total', 'Net'],
    ['outstanding', 'Outstanding'],
] as const;

export default function Index({
    admin,
    base,
    rows,
    filter,
    summary,
    bank,
    currency,
    page,
    hasNext,
    canChangeBank,
}: Props) {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(filter)) {
        if (value && (admin || key !== 'property')) query.set(key, value);
    }
    const pageUrl = (next: number) =>
        `${base}?${new URLSearchParams({ ...Object.fromEntries(query), page: String(next) })}`;
    return (
        <AppLayout title={admin ? 'Commissions' : 'Payouts'}>
            <div className="flex flex-wrap gap-4 text-sm">
                <Link href={`${base}/vouchers`} className="underline">
                    Payout vouchers
                </Link>
                {admin && (
                    <Link href="/admin/settings/commissions" className="underline">
                        Commission rates
                    </Link>
                )}
                <a href={`${base}/export?${query}`} className="underline">
                    Download CSV
                </a>
            </div>
            {summary && (
                <div className="grid gap-3 md:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>{Number(summary.next_amount) < 0 ? 'You owe Roommah' : 'Next payout'}</CardTitle>
                        </CardHeader>
                        <CardContent>
                            {formatMoney(summary.next_amount, currency)} · {summary.next_date}
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>Last payout</CardTitle>
                        </CardHeader>
                        <CardContent>
                            {summary.last_paid ? (
                                <Link href={`${base}/vouchers/${summary.last_paid.id}`} className="underline">
                                    {formatMoney(summary.last_paid.amount, currency)} · {summary.last_paid.paid_on}
                                </Link>
                            ) : (
                                'No transfers recorded.'
                            )}
                        </CardContent>
                    </Card>
                </div>
            )}
            <Form action={base} method="get" className="flex flex-wrap items-end gap-3">
                {admin && <CommissionField label="Property code" name="property" defaultValue={filter.property} />}
                <CommissionField label="From" name="from" type="date" defaultValue={filter.from} />
                <CommissionField label="Through" name="to" type="date" defaultValue={filter.to} />
                <FinanceSelect label="Service" name="service" defaultValue={filter.service}>
                    <ServiceOptions>
                        <option value="">All services</option>
                    </ServiceOptions>
                </FinanceSelect>
                <Button variant="outline" type="submit">
                    Filter
                </Button>
            </Form>
            <Table>
                <TableHeader>
                    <TableRow>
                        {admin && <TableHead>Property</TableHead>}
                        <TableHead>Booking</TableHead>
                        {moneyColumns.map(([key, label]) => (
                            <TableHead key={key} className="text-right">
                                {label}
                            </TableHead>
                        ))}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {!rows?.length && (
                        <TableRow>
                            <TableCell colSpan={admin ? 9 : 8}>No booking entries in this period.</TableCell>
                        </TableRow>
                    )}
                    {rows?.map((row) => (
                        <TableRow key={`${row.property_code}/${row.booking_hold_id}/${row.stay_id}`}>
                            {admin && (
                                <TableCell>
                                    <Link
                                        className="underline"
                                        href={`/admin/properties/${row.property_code}/commissions`}
                                    >
                                        {row.property_code}
                                    </Link>
                                </TableCell>
                            )}
                            <TableCell>{row.reference}</TableCell>
                            {moneyColumns.map(([key]) => (
                                <TableCell className="text-right tabular-nums" key={key}>
                                    {formatMoney(row[key], currency)}
                                </TableCell>
                            ))}
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <div className="flex gap-4 text-sm">
                {page > 1 && (
                    <Link href={pageUrl(page - 1)} className="underline">
                        Previous
                    </Link>
                )}
                {hasNext && (
                    <Link href={pageUrl(page + 1)} className="underline">
                        Next
                    </Link>
                )}
            </div>
            {canChangeBank && <BankForm action={`${base}/account`} bank={bank} />}
        </AppLayout>
    );
}

function BankForm({ action, bank }: { action: string; bank?: Bank }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Payout bank account</CardTitle>
            </CardHeader>
            <CardContent>
                <Form action={action} method="put" resetOnSuccess={['account']} className="grid gap-3">
                    {({ processing, errors }) => (
                        <>
                            {bank?.last_four && <p className="text-sm">Saved account ending in {bank.last_four}</p>}
                            <div className="flex flex-wrap items-end gap-3">
                                <CommissionField
                                    label="Bank name"
                                    name="bank"
                                    defaultValue={bank?.bank_name}
                                    required
                                />
                                <CommissionField
                                    label="Account holder"
                                    name="beneficiary"
                                    defaultValue={bank?.beneficiary}
                                    required
                                />
                                <CommissionField
                                    label="Account number"
                                    name="account"
                                    type="password"
                                    autoComplete="off"
                                    required
                                />
                                <Button type="submit" disabled={processing}>
                                    Save bank account
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
