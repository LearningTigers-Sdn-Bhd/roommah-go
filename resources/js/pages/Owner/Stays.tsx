import { Head, Link, router } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    propertyCode: string;
    stays: {
        rows: {
            stayId: number;
            unitId: number;
            unitName: string;
            unitTypeName: string;
            firstNight: string;
            lastNight: string;
            nights: number;
            guests: string;
            status: BadgeData;
            source: string | null;
            amount: string | null;
        }[];
        units: { id: number; name: string; unitTypeName: string }[];
        from: string;
        to: string;
        unitId: number | null;
        page: number;
        totalPages: number;
        total: number;
        showAmounts: boolean;
        currency: string;
    };
};

export default function OwnerStays({ propertyCode, stays }: Props) {
    const base = `/owner/${propertyCode}/stays`;
    const unitItems = [
        { value: 'all', label: 'All units' },
        ...stays.units.map((u) => ({ value: String(u.id), label: `${u.name} · ${u.unitTypeName}` })),
    ];

    const applyFilter = (patch: Record<string, string | undefined>) => {
        router.get(base, {
            from: patch.from ?? stays.from,
            to: patch.to ?? stays.to,
            unit: patch.unit === 'all' ? undefined : (patch.unit ?? (stays.unitId ? String(stays.unitId) : undefined)),
            page: patch.page ?? '1',
        });
    };

    return (
        <OwnerLayout title="Stays">
            <Head title="Stays · Owner portal" />

            <Card>
                <CardHeader>
                    <CardTitle>Filter stays</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-4 sm:grid-cols-3">
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="stays-from">From</Label>
                        <Input
                            id="stays-from"
                            type="date"
                            defaultValue={stays.from}
                            onChange={(e) => e.target.value && applyFilter({ from: e.target.value })}
                        />
                    </div>
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="stays-to">To</Label>
                        <Input
                            id="stays-to"
                            type="date"
                            defaultValue={stays.to}
                            onChange={(e) => e.target.value && applyFilter({ to: e.target.value })}
                        />
                    </div>
                    <div className="flex flex-col gap-1.5">
                        <Label>Unit</Label>
                        <Select
                            items={unitItems}
                            value={stays.unitId ? String(stays.unitId) : 'all'}
                            onValueChange={(v) => applyFilter({ unit: v ?? 'all' })}
                        >
                            <SelectTrigger>
                                <SelectValue />
                            </SelectTrigger>
                            <SelectPopup>
                                {unitItems.map((it) => (
                                    <SelectItem key={it.value} value={it.value}>
                                        {it.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardContent className="pt-6">
                    {stays.rows.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No stays in this date range.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Owner stays table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Unit</TableHead>
                                        <TableHead>Owned nights</TableHead>
                                        <TableHead>Guests</TableHead>
                                        <TableHead>Source</TableHead>
                                        <TableHead>Status</TableHead>
                                        {stays.showAmounts && (
                                            <TableHead className="text-right">Amount ({stays.currency})</TableHead>
                                        )}
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {stays.rows.map((row) => (
                                        <TableRow key={`${row.stayId}-${row.unitId}`}>
                                            <TableCell className="font-medium">
                                                <Link href={`${base}/${row.stayId}`} className="underline">
                                                    {row.unitName}
                                                </Link>
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                {row.firstNight} → {row.lastNight} ({row.nights})
                                            </TableCell>
                                            <TableCell>{row.guests}</TableCell>
                                            <TableCell>{row.source ?? '—'}</TableCell>
                                            <TableCell>
                                                <StatusBadge badge={row.status} />
                                            </TableCell>
                                            {stays.showAmounts && (
                                                <TableCell className="text-right tabular-nums">
                                                    {row.amount ?? '—'}
                                                </TableCell>
                                            )}
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                    {stays.totalPages > 1 && (
                        <div className="mt-4 flex items-center justify-between text-sm">
                            <span className="text-muted-foreground tabular-nums">
                                Page {stays.page} of {stays.totalPages} ({stays.total} total)
                            </span>
                            <div className="flex gap-2">
                                <Button
                                    size="sm"
                                    variant="outline"
                                    disabled={stays.page <= 1}
                                    onClick={() => applyFilter({ page: String(stays.page - 1) })}
                                >
                                    Previous
                                </Button>
                                <Button
                                    size="sm"
                                    variant="outline"
                                    disabled={stays.page >= stays.totalPages}
                                    onClick={() => applyFilter({ page: String(stays.page + 1) })}
                                >
                                    Next
                                </Button>
                            </div>
                        </div>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
