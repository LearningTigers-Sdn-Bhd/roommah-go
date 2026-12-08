import { Head, Link } from '@inertiajs/react';
import { Upload } from 'lucide-react';
import { useMemo, useState } from 'react';

import { AddCompanyDialog } from '@/components/pms/city-ledger/add-company-dialog';
import type { CompanyRow, EnumOption } from '@/components/pms/city-ledger/types';
import { Badge } from '@/components/ui/badge';
import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    companies: CompanyRow[];
    types: EnumOption[];
    markets: EnumOption[];
    canManage: boolean;
    currency: string;
    urls: { index: string; bulk: string };
};

export default function CompaniesIndex({ companies, types, markets, canManage, currency, urls }: Props) {
    const [search, setSearch] = useState('');
    const [typeFilter, setTypeFilter] = useState('all');
    const [statusFilter, setStatusFilter] = useState('all');

    const typeItems = useMemo(() => [{ value: 'all', label: 'All types' }, ...types], [types]);
    const statusItems = [
        { value: 'all', label: 'All statuses' },
        { value: 'active', label: 'Active' },
        { value: 'suspended', label: 'Suspended' },
    ];

    const filtered = useMemo(() => {
        const needle = search.trim().toLowerCase();
        return companies.filter((company) => {
            if (needle && !company.name.toLowerCase().includes(needle)) return false;
            if (typeFilter !== 'all' && company.type !== typeFilter) return false;
            if (statusFilter !== 'all' && company.status.value !== statusFilter) return false;
            return true;
        });
    }, [companies, search, typeFilter, statusFilter]);

    return (
        <AppLayout
            title="Companies"
            actions={
                canManage ? (
                    <>
                        <Link href={urls.bulk} className={buttonVariants({ variant: 'outline' })}>
                            <Upload className="size-4" aria-hidden="true" />
                            Bulk add
                        </Link>
                        <AddCompanyDialog storeUrl={urls.index} types={types} markets={markets} currency={currency} />
                    </>
                ) : undefined
            }
        >
            <Head title="Companies" />
            <div className="flex flex-wrap items-center gap-3">
                <Input
                    type="search"
                    placeholder="Search companies"
                    aria-label="Search companies"
                    className="max-w-xs"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                />
                <Select items={typeItems} value={typeFilter} onValueChange={(v) => setTypeFilter(v ?? 'all')}>
                    <SelectTrigger className="w-40" aria-label="Filter by type">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {typeItems.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
                <Select items={statusItems} value={statusFilter} onValueChange={(v) => setStatusFilter(v ?? 'all')}>
                    <SelectTrigger className="w-40" aria-label="Filter by status">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {statusItems.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <Card>
                <CardContent className="p-0">
                    {filtered.length === 0 ? (
                        <div className="px-6 py-10 text-center text-sm text-muted-foreground">
                            {companies.length === 0
                                ? 'No companies yet. Add corporate accounts, travel agents, or government bodies.'
                                : 'No companies match the current filters.'}
                        </div>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Type</TableHead>
                                    <TableHead>Billing</TableHead>
                                    <TableHead className="text-right">Exposure ({currency})</TableHead>
                                    <TableHead className="text-right">Credit limit ({currency})</TableHead>
                                    <TableHead className="text-right">Terms</TableHead>
                                    <TableHead>Status</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {filtered.map((company) => (
                                    <TableRow key={company.id}>
                                        <TableCell className="font-medium">
                                            <Link href={company.showUrl} className="hover:underline">
                                                {company.name}
                                            </Link>
                                        </TableCell>
                                        <TableCell className="text-muted-foreground">{company.typeLabel}</TableCell>
                                        <TableCell className="text-muted-foreground">
                                            {company.directBillEnabled ? 'Direct billing' : 'Pay at check-out'}
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{company.exposure}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {company.creditLimit ?? '—'}
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {company.paymentTermsDays !== null ? `${company.paymentTermsDays} d` : '—'}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex flex-wrap gap-1.5">
                                                <StatusBadge badge={company.status} />
                                                {company.overLimit && <Badge variant="error">Over limit</Badge>}
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
