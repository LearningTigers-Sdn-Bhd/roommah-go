import { Form, Link } from '@inertiajs/react';

import {
    CommissionField,
    FinanceFormErrors,
    FinanceSelect,
    formatMoney,
} from '@/components/pms/commissions/commission-fields';
import {
    type EInvoiceDocument,
    einvoiceKinds,
    einvoiceStatuses,
    formatInvoiceTime,
} from '@/components/pms/einvoice/einvoice-labels';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    rows: EInvoiceDocument[] | null;
    base: string;
    page: number;
    hasNext: boolean;
    search: string;
    kind: string;
    status: string;
    settingsUrl: string;
    currency: string;
    canManage: boolean;
    ready: boolean;
    previousMonth: string;
};

export default function Index({
    rows,
    base,
    page,
    hasNext,
    search,
    kind,
    status,
    settingsUrl,
    currency,
    canManage,
    ready,
    previousMonth,
}: Props) {
    const pageUrl = (next: number) => `${base}?${new URLSearchParams({ search, kind, status, page: String(next) })}`;
    return (
        <AppLayout title="E-invoices">
            <Link className="text-sm underline" href={settingsUrl}>
                E-invoicing settings
            </Link>
            {canManage && (
                <Form action={`${base}/months`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-wrap items-end gap-3">
                                <CommissionField
                                    label="Summary month"
                                    name="month"
                                    type="month"
                                    defaultValue={previousMonth}
                                    required
                                />
                                <Button type="submit" disabled={processing || !ready}>
                                    Submit monthly summary
                                </Button>
                            </div>
                            {!ready && (
                                <p className="mt-2 text-sm text-muted-foreground">
                                    Complete e-invoice setup to submit a monthly summary.
                                </p>
                            )}
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
            <Form action={base} method="get" className="flex flex-wrap items-end gap-3">
                <CommissionField label="Number, buyer or booking" name="search" defaultValue={search} />
                <FinanceSelect label="Document type" name="kind" defaultValue={kind}>
                    <option value="">All types</option>
                    {Object.entries(einvoiceKinds).map(([value, label]) => (
                        <option value={value} key={value}>
                            {label}
                        </option>
                    ))}
                </FinanceSelect>
                <FinanceSelect label="Status" name="status" defaultValue={status}>
                    <option value="">All statuses</option>
                    {Object.entries(einvoiceStatuses).map(([value, label]) => (
                        <option value={value} key={value}>
                            {label}
                        </option>
                    ))}
                </FinanceSelect>
                <Button variant="outline" type="submit">
                    Filter
                </Button>
            </Form>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Number</TableHead>
                        <TableHead>Buyer</TableHead>
                        <TableHead>Type</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Prepared</TableHead>
                        <TableHead className="text-right">Total</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {!rows?.length && (
                        <TableRow>
                            <TableCell colSpan={6}>No e-invoices found.</TableCell>
                        </TableRow>
                    )}
                    {rows?.map((doc) => (
                        <TableRow key={doc.id}>
                            <TableCell>
                                <Link className="underline" href={`${base}/${doc.id}`}>
                                    {doc.number}
                                </Link>
                            </TableCell>
                            <TableCell>{doc.buyer_name}</TableCell>
                            <TableCell>{einvoiceKinds[doc.kind]}</TableCell>
                            <TableCell>{einvoiceStatuses[doc.status]}</TableCell>
                            <TableCell>{formatInvoiceTime(doc.created_at)}</TableCell>
                            <TableCell className="text-right tabular-nums">
                                {formatMoney(doc.total, currency)}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <div className="flex gap-3 text-sm">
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
        </AppLayout>
    );
}
