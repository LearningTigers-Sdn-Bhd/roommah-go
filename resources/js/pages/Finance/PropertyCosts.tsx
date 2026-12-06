import { Form, Head, router } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import type { UnitOption } from '@/components/pms/owners/types';
import type { CostStay } from '@/components/pms/statements/stay-cost-field';
import { PropertyCostDialog } from '@/components/pms/statements/property-cost-dialog';
import type { PropertyCostRow } from '@/components/pms/statements/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    costs: PropertyCostRow[];
    stays: CostStay[];
    units: UnitOption[];
    month: string;
    defaultMonth: string;
    today: string;
    currency: string;
    categoryOptions: EnumOption[];
    recurrenceOptions: EnumOption[];
    scopeOptions: EnumOption[];
    allocationOptions: EnumOption[];
    canManage: boolean;
    baseUrl: string;
};

export default function PropertyCosts({
    costs,
    stays,
    units,
    month,
    defaultMonth,
    today,
    currency,
    categoryOptions,
    recurrenceOptions,
    scopeOptions,
    allocationOptions,
    canManage,
    baseUrl,
}: Props) {
    const [dialog, setDialog] = useState<{ open: boolean; cost: PropertyCostRow | null }>({ open: false, cost: null });
    const [filterMonth, setFilterMonth] = useState(month === 'all' ? '' : month);

    const applyFilter = (next: string) => {
        setFilterMonth(next);
        router.get(baseUrl, next ? { month: next } : {}, { preserveState: true, preserveScroll: true });
    };

    return (
        <AppLayout
            title="Property costs"
            actions={
                canManage ? (
                    <Button size="sm" onClick={() => setDialog({ open: true, cost: null })}>
                        <Plus className="size-3.5" aria-hidden="true" />
                        Add cost
                    </Button>
                ) : undefined
            }
        >
            <Head title="Property costs" />

            <Card>
                <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div>
                        <CardTitle>Recurring and one-off costs</CardTitle>
                        <CardDescription>
                            Shared across units before owner management fees. Already-issued statements stay unchanged
                            unless reissued.
                        </CardDescription>
                    </div>
                    <div className="flex items-end gap-2">
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="costs-month-filter" className="text-xs">
                                Filter by month
                            </Label>
                            <Input
                                id="costs-month-filter"
                                type="month"
                                value={filterMonth}
                                onChange={(e) => applyFilter(e.target.value)}
                                className="w-40 tabular-nums"
                            />
                        </div>
                        {filterMonth && (
                            <Button size="sm" variant="outline" onClick={() => applyFilter('')}>
                                Show all
                            </Button>
                        )}
                    </div>
                </CardHeader>
                <CardContent>
                    {costs.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No active costs for this selection.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Property costs table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Cost</TableHead>
                                        <TableHead>Schedule</TableHead>
                                        <TableHead>Split</TableHead>
                                        <TableHead className="text-right">Amount ({currency})</TableHead>
                                        {canManage && <TableHead className="text-right">Actions</TableHead>}
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {costs.map((cost) => (
                                        <TableRow key={cost.id}>
                                            <TableCell>
                                                <div className="flex items-center gap-2">
                                                    <span className="font-medium">{cost.name}</span>
                                                    <Badge variant="outline">{cost.categoryLabel}</Badge>
                                                </div>
                                                {cost.notes && (
                                                    <p className="text-xs text-muted-foreground">{cost.notes}</p>
                                                )}
                                            </TableCell>
                                            <TableCell className="tabular-nums text-sm">
                                                {cost.recurrence === 'once'
                                                    ? `Once on ${cost.startsOn}`
                                                    : `Monthly from ${cost.startsOn}${cost.endsOn ? ` to ${cost.endsOn}` : ''}`}
                                            </TableCell>
                                            <TableCell className="text-sm">
                                                <div>{cost.allocationLabel}</div>
                                                <div className="text-xs text-muted-foreground">
                                                    {cost.scope === 'all_units'
                                                        ? 'All active units'
                                                        : cost.unitNames.join(', ')}
                                                </div>
                                            </TableCell>
                                            <TableCell className="text-right font-medium tabular-nums">
                                                {cost.amount}
                                            </TableCell>
                                            {canManage && (
                                                <TableCell className="text-right">
                                                    <div className="flex justify-end gap-1.5">
                                                        <Button
                                                            size="sm"
                                                            variant="ghost"
                                                            onClick={() => setDialog({ open: true, cost })}
                                                        >
                                                            Edit
                                                        </Button>
                                                        {cost.recurrence === 'monthly' && !cost.endsOn && (
                                                            <Form action={`${baseUrl}/${cost.id}/stop`} method="post">
                                                                {({ processing }) => (
                                                                    <>
                                                                        <input
                                                                            type="hidden"
                                                                            name="month"
                                                                            value={defaultMonth}
                                                                        />
                                                                        <Button
                                                                            type="submit"
                                                                            size="sm"
                                                                            variant="outline"
                                                                            loading={processing}
                                                                        >
                                                                            Stop
                                                                        </Button>
                                                                    </>
                                                                )}
                                                            </Form>
                                                        )}
                                                        <Form action={`${baseUrl}/${cost.id}`} method="delete">
                                                            {({ processing }) => (
                                                                <Button
                                                                    type="submit"
                                                                    size="sm"
                                                                    variant="ghost"
                                                                    loading={processing}
                                                                >
                                                                    Archive
                                                                </Button>
                                                            )}
                                                        </Form>
                                                    </div>
                                                </TableCell>
                                            )}
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>

            {dialog.open && (
                <PropertyCostDialog
                    open={dialog.open}
                    onOpenChange={(open) => setDialog({ open, cost: open ? dialog.cost : null })}
                    actionUrl={dialog.cost ? `${baseUrl}/${dialog.cost.id}` : baseUrl}
                    method={dialog.cost ? 'put' : 'post'}
                    cost={dialog.cost}
                    units={units}
                    stays={stays}
                    today={today}
                    categoryOptions={categoryOptions}
                    recurrenceOptions={recurrenceOptions}
                    scopeOptions={scopeOptions}
                    allocationOptions={allocationOptions}
                />
            )}
        </AppLayout>
    );
}
