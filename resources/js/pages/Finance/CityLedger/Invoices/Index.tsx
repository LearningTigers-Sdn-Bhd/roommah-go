import { Form, Head, Link } from '@inertiajs/react';

import { InvoicePagination } from '@/components/pms/city-ledger/invoice-pagination';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Option = { value: string; label: string };
type Invoice = {
    id: number;
    number: string;
    type_label: string;
    company_name: string;
    issued_on: string;
    due_on: string | null;
    overdue: boolean;
    amount: string;
    balance: string | null;
    status_badge: BadgeData;
    migrated: boolean;
};
type Props = {
    invoices: Invoice[];
    filter: { search: string; type: string; status: string };
    page: number;
    more: boolean;
    url: string;
    currency: string;
    types: Option[];
    statuses: Option[];
};

export default function Index({ invoices, filter, page, more, url, currency, types, statuses }: Props) {
    return (
        <AppLayout title="AR invoices">
            <Head title="AR invoices" />
            <Form action={url} method="get" className="flex flex-wrap items-end gap-3" key={JSON.stringify(filter)}>
                {({ processing }) => (
                    <>
                        <div className="grid gap-1.5">
                            <Label htmlFor="invoice-search">Search</Label>
                            <Input
                                id="invoice-search"
                                name="search"
                                defaultValue={filter.search}
                                placeholder="Invoice number or company"
                            />
                        </div>
                        <InvoiceFilter name="type" label="Type" selected={filter.type} options={types} />
                        <InvoiceFilter name="status" label="Status" selected={filter.status} options={statuses} />
                        <Button type="submit" variant="outline" loading={processing}>
                            Apply filters
                        </Button>
                    </>
                )}
            </Form>
            <Card>
                <Table className="tabular-nums">
                    <TableHeader>
                        <TableRow>
                            <TableHead>Number</TableHead>
                            <TableHead>Company</TableHead>
                            <TableHead>Type</TableHead>
                            <TableHead>Issued</TableHead>
                            <TableHead>Due</TableHead>
                            <TableHead className="text-right">Amount ({currency})</TableHead>
                            <TableHead className="text-right">Balance ({currency})</TableHead>
                            <TableHead>Status</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {invoices.map((invoice) => (
                            <TableRow key={invoice.id}>
                                <TableCell>
                                    <Link href={`${url}/${invoice.id}`} className="font-medium underline">
                                        {invoice.number}
                                    </Link>
                                </TableCell>
                                <TableCell>{invoice.company_name}</TableCell>
                                <TableCell>{invoice.type_label}</TableCell>
                                <TableCell>{invoice.issued_on}</TableCell>
                                <TableCell>
                                    {invoice.overdue ? (
                                        <span
                                            className="text-destructive"
                                            aria-label={`Overdue since ${invoice.due_on}`}
                                        >
                                            {invoice.due_on}
                                        </span>
                                    ) : (
                                        (invoice.due_on ?? '—')
                                    )}
                                </TableCell>
                                <TableCell className="text-right">{invoice.amount}</TableCell>
                                <TableCell className="text-right">{invoice.balance ?? '—'}</TableCell>
                                <TableCell>
                                    <div className="flex flex-wrap items-center gap-2">
                                        {invoice.migrated && <Badge variant="outline">Migrated</Badge>}
                                        <StatusBadge badge={invoice.status_badge} />
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))}
                        {invoices.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={8} className="text-center text-muted-foreground">
                                    No invoices match your filters.
                                </TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </Card>
            <InvoicePagination
                page={page}
                more={more}
                href={(next) => `${url}?${new URLSearchParams({ ...filter, page: String(next) })}`}
            />
        </AppLayout>
    );
}

function InvoiceFilter({
    label,
    name,
    selected,
    options,
}: {
    label: string;
    name: string;
    selected: string;
    options: Option[];
}) {
    const items = [{ value: '', label: 'All' }, ...options];
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={`invoice-filter-${name}`}>{label}</Label>
            <Select name={name} items={items} defaultValue={selected || ''}>
                <SelectTrigger id={`invoice-filter-${name}`}>
                    <SelectValue />
                </SelectTrigger>
                <SelectPopup>
                    {items.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                            {option.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}
