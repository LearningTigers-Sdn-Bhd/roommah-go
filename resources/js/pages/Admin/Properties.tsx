import { Head, Link } from '@inertiajs/react';
import { Building2 } from 'lucide-react';

import { CreatePropertySheet } from '@/components/pms/admin/create-property-sheet';
import { PropertyDirectoryFilters, type DirectoryFilters } from '@/components/pms/admin/property-directory-filters';
import { PropertyPagination, SortHead } from '@/components/pms/admin/property-directory-table';
import { EmptyState } from '@/components/pms/empty-state';
import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { formatDate } from '@/components/pms/admin/property/types';
import { PropertyStatusTabs } from '@/components/pms/admin/property-status-tabs';

import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type PropertyRow = {
    id: number;
    code: string;
    name: string;
    type: string;
    city: string | null;
    owner: string | null;
    partner_id: number | null;
    currency: string;
    status: BadgeData;
    go_live_review_url?: string;
    created_at: string;
};

type Props = {
    properties: PropertyRow[];
    storeUrl: string;
    filters: DirectoryFilters;
    types: { value: string; label: string }[];
    partners: { id: number; name: string }[];
    counts: { status: string; count: number }[];
    total: number;
    pageSize: number;
};

export default function Properties({ properties, storeUrl, filters, types, partners, counts, total, pageSize }: Props) {
    return (
        <AppLayout
            title="Properties"
            description="Every property on the platform. Open one to manage its settings, team and status."
            actions={<CreatePropertySheet storeUrl={storeUrl} types={types} />}
        >
            <Head title="Admin · Properties" />
            <PropertyStatusTabs filters={filters} counts={counts} />
            <PropertyDirectoryFilters
                filters={filters}
                types={types}
                partners={partners.map((partner) => ({ value: String(partner.id), label: partner.name }))}
            />
            <div
                className="overflow-hidden rounded-xl border bg-card shadow-xs/5 empty:hidden"
                hidden={properties.length === 0}
            >
                <Table>
                    <TableHeader className="bg-muted/40">
                        <TableRow>
                            <SortHead label="Code" field="code" filters={filters} className="w-28" />
                            <SortHead label="Property" field="name" filters={filters} />
                            <TableHead className="hidden xl:table-cell">Type</TableHead>
                            <TableHead className="hidden lg:table-cell">City</TableHead>
                            <TableHead className="hidden md:table-cell">Owner</TableHead>
                            <TableHead className="hidden lg:table-cell">Partner</TableHead>
                            <TableHead>Status</TableHead>
                            <SortHead
                                label="Created"
                                field="created"
                                filters={filters}
                                className="hidden sm:table-cell"
                            />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {properties.map((p) => (
                            <TableRow key={p.id}>
                                <TableCell className="font-mono text-xs">{p.code}</TableCell>
                                <TableCell>
                                    <Link
                                        href={`/admin/properties/${p.code}`}
                                        className="font-medium text-primary hover:underline"
                                    >
                                        {p.name}
                                    </Link>
                                </TableCell>
                                <TableCell className="hidden xl:table-cell">{p.type || '—'}</TableCell>
                                <TableCell className="hidden lg:table-cell">{p.city ?? '—'}</TableCell>
                                <TableCell className="hidden md:table-cell">{p.owner ?? 'No owner yet'}</TableCell>
                                <TableCell className="hidden lg:table-cell">
                                    {partners.find((partner) => partner.id === p.partner_id)?.name ?? 'Direct'}
                                </TableCell>
                                <TableCell>
                                    <div className="flex flex-wrap items-center gap-2">
                                        <PropertyStatusDot badge={p.status} />
                                        {p.go_live_review_url && (
                                            <Link
                                                href={p.go_live_review_url}
                                                className="text-sm font-medium text-primary hover:underline"
                                            >
                                                Review
                                            </Link>
                                        )}
                                    </div>
                                </TableCell>
                                <TableCell className="hidden tabular-nums sm:table-cell">
                                    {formatDate(p.created_at)}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>
            {properties.length === 0 && (
                <EmptyState
                    icon={Building2}
                    title="No properties match"
                    description="Try a different search, or clear the status, type and partner filters."
                />
            )}
            <PropertyPagination filters={filters} total={total} pageSize={pageSize} />
        </AppLayout>
    );
}
