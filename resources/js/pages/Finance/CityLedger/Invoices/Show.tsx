import { Head, Link } from '@inertiajs/react';

import { ConfirmArAction } from '@/components/pms/city-ledger/confirm-action';
import { CreditNoteDialog } from '@/components/pms/city-ledger/credit-note-dialog';
import { InvoiceCreditNotes } from '@/components/pms/city-ledger/invoice-credit-notes';
import { InvoiceAllocations, type Allocation } from '@/components/pms/city-ledger/invoice-allocations';
import { InvoicePagination } from '@/components/pms/city-ledger/invoice-pagination';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Invoice = {
    id: number;
    number: string;
    type_label: string;
    company_id: number;
    company_name: string;
    credit_for_invoice_id: number | null;
    parent_number: string | null;
    issued_on: string;
    due_on: string | null;
    overdue: boolean;
    amount: string;
    balance: string | null;
    credit_total: string;
    allocated_total: string;
    reason: string | null;
    status: string;
    status_badge: BadgeData;
    migrated: boolean;
};
type Line = { id: number; service_date: string; description: string; amount: string; unit: string; guest: string };
type Props = {
    invoice: Invoice;
    lines: Line[];
    creditNotes: Invoice[];
    allocations: Allocation[];
    canReverse: boolean;
    currency: string;
    page: number;
    more: boolean;
    folioUrl: string;
    propertyCode: string;
    canVoid: boolean;
    canCredit: boolean;
    canDownload: boolean;
};

export default function Show({
    invoice,
    lines,
    creditNotes,
    allocations,
    canReverse,
    currency,
    page,
    more,
    folioUrl,
    propertyCode,
    canVoid,
    canCredit,
    canDownload,
}: Props) {
    const cityUrl = `/p/${propertyCode}/finance/city-ledger`;
    const url = `${cityUrl}/invoices/${invoice.id}`;
    const credits = creditNotes.filter((note) => note.status !== 'void').map((note) => note.number);
    const hasAllocations = Number(invoice.allocated_total) > 0;
    const title = invoice.migrated ? `Old system · ${invoice.number}` : `${invoice.type_label} ${invoice.number}`;
    return (
        <AppLayout
            title={title}
            actions={
                <div className="flex flex-wrap gap-2">
                    {canDownload && (
                        <a href={`${url}/pdf`} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            Download PDF
                        </a>
                    )}
                    {canCredit && (
                        <CreditNoteDialog
                            url={`${url}/credit-notes`}
                            currency={currency}
                            balance={invoice.balance ?? '0.00'}
                            credits={credits}
                        />
                    )}
                    {canVoid && (
                        <ConfirmArAction
                            url={`${url}/void`}
                            title={`Void ${invoice.type_label.toLowerCase()}`}
                            destructive
                            blocked={credits.length > 0 || hasAllocations}
                            description={`Void ${invoice.number}. The document stays in the city ledger with a Void status.`}
                        >
                            {credits.length > 0 && <p>Void {credits.join(', ')} first.</p>}
                            {hasAllocations && <p>Reverse all active allocations first.</p>}
                        </ConfirmArAction>
                    )}
                </div>
            }
        >
            <Head title={title} />
            <Link href={`${cityUrl}/invoices`} className="self-start text-sm underline">
                AR invoices
            </Link>
            <Card>
                <CardHeader className="flex flex-wrap items-center justify-between gap-3">
                    <CardTitle>
                        <Link href={`${cityUrl}/companies/${invoice.company_id}`} className="underline">
                            {invoice.company_name}
                        </Link>
                    </CardTitle>
                    <div className="flex flex-wrap items-center gap-2">
                        {invoice.migrated && <Badge variant="outline">Migrated</Badge>}
                        <StatusBadge badge={invoice.status_badge} />
                    </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-3 text-sm tabular-nums">
                    <dl className="grid gap-3 sm:grid-cols-3">
                        <Fact label="Issued" value={invoice.issued_on} />
                        {invoice.due_on && <Fact label="Due" value={invoice.due_on} danger={invoice.overdue} />}
                        <Fact label={`Amount (${currency})`} value={invoice.amount} />
                        {invoice.balance !== null && (
                            <>
                                <Fact label={`Credit notes (${currency})`} value={invoice.credit_total} />
                                <Fact label={`Allocated (${currency})`} value={invoice.allocated_total} />
                                <Fact label={`Balance (${currency})`} value={invoice.balance} />
                            </>
                        )}
                        {invoice.reason && <Fact label="Reason" value={invoice.reason} />}
                    </dl>
                    {folioUrl && (
                        <Link href={folioUrl} className="self-start underline">
                            View folio
                        </Link>
                    )}
                    {invoice.credit_for_invoice_id && (
                        <Link
                            href={`${cityUrl}/invoices/${invoice.credit_for_invoice_id}`}
                            className="self-start underline"
                        >
                            Invoice {invoice.parent_number}
                        </Link>
                    )}
                </CardContent>
            </Card>
            {lines.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Folio lines</CardTitle>
                    </CardHeader>
                    <Table className="tabular-nums">
                        <TableHeader>
                            <TableRow>
                                <TableHead>Date</TableHead>
                                <TableHead>Description</TableHead>
                                <TableHead>Unit and guest</TableHead>
                                <TableHead className="text-right">Amount ({currency})</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {lines.map((line) => (
                                <TableRow key={line.id}>
                                    <TableCell>{line.service_date}</TableCell>
                                    <TableCell>{line.description}</TableCell>
                                    <TableCell>{[line.unit, line.guest].filter(Boolean).join(' · ')}</TableCell>
                                    <TableCell className="text-right">{line.amount}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </Card>
            )}
            <InvoicePagination page={page} more={more} href={(next) => `${url}?page=${next}`} />
            {invoice.balance !== null && (
                <InvoiceAllocations
                    allocations={allocations}
                    paymentsUrl={`${cityUrl}/companies/${invoice.company_id}/payments`}
                    currency={currency}
                    canReverse={canReverse}
                />
            )}
            {creditNotes.length > 0 && (
                <InvoiceCreditNotes notes={creditNotes} currency={currency} indexUrl={`${cityUrl}/invoices`} />
            )}
        </AppLayout>
    );
}

function Fact({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
    return (
        <div>
            <dt className="text-muted-foreground">{label}</dt>
            <dd className={danger ? 'font-medium text-destructive' : 'font-medium'}>{value}</dd>
        </div>
    );
}
