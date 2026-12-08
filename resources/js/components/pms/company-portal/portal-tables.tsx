import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { buttonVariants } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type BookingRow = {
    id: number;
    code: string;
    reference: string;
    external_reference: string | null;
    guest_name: string;
    arrival: string;
    departure: string;
    status: string;
};
export type InvoiceRow = {
    id: number;
    number: string;
    issued_on: string;
    due_on: string | null;
    amount: string;
    balance: string;
    status: string;
    has_pdf: boolean;
};
export type BalanceSummary = { balance: string; overdue: string; credit: string };

export function PortalTable({
    columns,
    rows,
    empty,
}: {
    columns: string[];
    rows: { key: number | string; cells: ReactNode[] }[];
    empty: string;
}) {
    if (rows.length === 0) return <p className="text-sm text-muted-foreground">{empty}</p>;
    return (
        <div className="overflow-x-auto rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        {columns.map((label) => (
                            <TableHead scope="col" key={label}>
                                {label}
                            </TableHead>
                        ))}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rows.map(({ key, cells }) => (
                        <TableRow key={key}>
                            {cells.map((cell, index) => (
                                <TableCell className="tabular-nums" key={columns[index]}>
                                    {cell}
                                </TableCell>
                            ))}
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </div>
    );
}

export function BookingTable({ bookings }: { bookings: BookingRow[] }) {
    return (
        <PortalTable
            columns={['Booking', 'Your reference', 'Guest', 'Arrival', 'Departure', 'Status']}
            empty="No bookings to show."
            rows={(bookings ?? []).map((b) => ({
                key: b.id,
                cells: [
                    <Link
                        href={`/portal/${b.code}/bookings/${b.id}`}
                        className="font-medium text-primary hover:underline"
                    >
                        {b.reference}
                    </Link>,
                    b.external_reference ?? '—',
                    b.guest_name,
                    b.arrival,
                    b.departure,
                    b.status,
                ],
            }))}
        />
    );
}

export function InvoiceTable({ invoices, base, currency }: { invoices: InvoiceRow[]; base: string; currency: string }) {
    return (
        <PortalTable
            columns={['Invoice', 'Issued', 'Due', `Amount (${currency})`, `Balance (${currency})`, 'Status']}
            empty="No invoices to show."
            rows={(invoices ?? []).map((i) => ({
                key: i.id,
                cells: [
                    i.has_pdf ? (
                        <a href={`${base}/statements/invoices/${i.id}/pdf`} className="text-primary hover:underline">
                            {i.number}
                        </a>
                    ) : (
                        i.number
                    ),
                    i.issued_on,
                    i.due_on ?? '—',
                    i.amount,
                    i.balance,
                    i.status,
                ],
            }))}
        />
    );
}

export function PortalStats({ items }: { items: [string, ReactNode][] }) {
    return (
        <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
            {items.map(([label, value]) => (
                <div key={label} className="rounded-lg border bg-card p-4">
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="text-lg font-semibold tabular-nums">{value}</dd>
                </div>
            ))}
        </dl>
    );
}

export function PortalPagination({ base, page, next }: { base: string; page: number; next: boolean }) {
    if (page <= 1 && !next) return null;
    const url = (p: number) => base + (base.includes('?') ? '&' : '?') + 'page=' + p;
    const classes = buttonVariants({ size: 'sm', variant: 'outline' });
    return (
        <nav aria-label="Pagination" className="flex items-center gap-2">
            {page > 1 && (
                <Link className={classes} href={url(page - 1)}>
                    Previous
                </Link>
            )}
            {next && (
                <Link className={classes} href={url(page + 1)}>
                    Next
                </Link>
            )}
        </nav>
    );
}
