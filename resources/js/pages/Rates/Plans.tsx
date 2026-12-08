import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { DayUseRateForm, type DayUsePlan } from '@/components/pms/rates/day-use-rate-form';
import { DerivedRateCreate } from '@/components/pms/rates/derived-rate-create';
import { PackagePlanForm, type PackagePlan } from '@/components/pms/rates/package-plan-form';
import { RatePlanActions } from '@/components/pms/rates/rate-plan-actions';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

interface RatePlanRow extends DayUsePlan, PackagePlan {
    id: number;
    name: string;
    pricing_basis: string;
    nightly_rate: string;
    active: boolean;
    archived_at: string | null;
    parent_rate_plan_id: number | null;
    derivation: string | null;
    derivation_value: string | null;
    needs_child_price_review: boolean;
}

type Props = {
    plans: RatePlanRow[];
    today: string;
    dayUseBasis: EnumOption;
    packageBasis: EnumOption;
    packageUnitOptions: EnumOption[];
    dropOutOptions: EnumOption[];
    unitTypes: { id: number; name: string; sell_unit?: 'unit' | 'bed' }[];
    followerTypes: Record<number, number[]> | null;
    listUrl: string;
    currency: string;
    canManage: boolean;
};

function rateSummary(plan: RatePlanRow, plans: RatePlanRow[], dayUseValue: string, pkgValue: string, currency: string) {
    if (plan.pricing_basis === dayUseValue) return 'By duration';
    if (plan.parent_rate_plan_id) {
        const base = plans.find((p) => p.id === plan.parent_rate_plan_id)?.name ?? 'base plan';
        const suffix = plan.derivation === 'percent' ? '%' : ` ${currency}`;
        return `Follows ${base} · ${plan.derivation_value}${suffix}`;
    }
    if (plan.pricing_basis === pkgValue) {
        const nights = plan.fixed_nights === 0 ? 'Day package' : `${plan.fixed_nights ?? 0} nights`;
        return `${nights} · ${(plan.package_unit ?? 'per_guest').replaceAll('_', ' ')}`;
    }
    return plan.nightly_rate;
}

export default function RatePlans({
    plans,
    unitTypes,
    followerTypes,
    listUrl,
    currency,
    canManage,
    today,
    dayUseBasis,
    packageBasis,
    packageUnitOptions,
    dropOutOptions,
}: Props) {
    const [dayUseForm, setDayUseForm] = useState<{ plan?: RatePlanRow; pricing?: boolean } | null>(null);
    const [packageForm, setPackageForm] = useState<{ plan?: RatePlanRow } | null>(null);
    const [parent, setParent] = useState<RatePlanRow | null>(null);
    const nightlyPlans = plans.filter(
        (p) =>
            p.active &&
            !p.archived_at &&
            p.pricing_basis !== dayUseBasis.value &&
            p.pricing_basis !== packageBasis.value,
    );

    return (
        <AppLayout title="Rate plans">
            <Head title="Rate plans" />
            <Card>
                <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                    <CardTitle>Rate plans</CardTitle>
                    {canManage && (
                        <div className="flex flex-wrap gap-2">
                            <Button variant="outline" onClick={() => setPackageForm({})}>
                                New package plan
                            </Button>
                            <Button onClick={() => setDayUseForm({})}>New day-use plan</Button>
                        </div>
                    )}
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Plan</TableHead>
                                <TableHead>Pricing</TableHead>
                                <TableHead>Rate</TableHead>
                                <TableHead>Status</TableHead>
                                {canManage && <TableHead>Actions</TableHead>}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {plans.map((plan) => (
                                <TableRow key={plan.id}>
                                    <TableCell className="font-medium">
                                        {plan.name}
                                        {plan.needs_child_price_review && !plan.parent_rate_plan_id && (
                                            <Badge variant="warning" className="ml-2">
                                                Check child prices
                                            </Badge>
                                        )}
                                    </TableCell>
                                    <TableCell className="capitalize">
                                        {plan.pricing_basis.replaceAll('_', ' ')}
                                    </TableCell>
                                    <TableCell className="tabular-nums">
                                        {rateSummary(plan, plans, dayUseBasis.value, packageBasis.value, currency)}
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant={plan.archived_at || !plan.active ? 'secondary' : 'success'}>
                                            {plan.archived_at || !plan.active ? 'Archived' : 'Active'}
                                        </Badge>
                                    </TableCell>
                                    {canManage && (
                                        <TableCell>
                                            <RatePlanActions
                                                plan={plan}
                                                dayUseValue={dayUseBasis.value}
                                                packageValue={packageBasis.value}
                                                listUrl={listUrl}
                                                hasFollowerTypes={!!followerTypes?.[plan.id]?.length}
                                                onEditDayUse={(p, pricing) => setDayUseForm({ plan: p, pricing })}
                                                onEditPackage={(p) => setPackageForm({ plan: p })}
                                                onCreateDerived={(p) => setParent(p)}
                                            />
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
            {dayUseForm && (
                <DayUseRateForm
                    {...dayUseForm}
                    unitTypes={unitTypes.filter((unitType) => unitType.sell_unit !== 'bed')}
                    linked={followerTypes?.[dayUseForm.plan?.id ?? 0] ?? []}
                    listUrl={listUrl}
                    today={today}
                    basis={dayUseBasis.value}
                    currency={currency}
                    onClose={() => setDayUseForm(null)}
                />
            )}
            {packageForm && (
                <PackagePlanForm
                    {...packageForm}
                    unitTypes={unitTypes}
                    linked={followerTypes?.[packageForm.plan?.id ?? 0] ?? []}
                    extraPlans={nightlyPlans}
                    unitOptions={packageUnitOptions}
                    dropOutOptions={dropOutOptions}
                    listUrl={listUrl}
                    basis={packageBasis.value}
                    currency={currency}
                    onClose={() => setPackageForm(null)}
                />
            )}
            {parent && (
                <DerivedRateCreate
                    parent={parent.name}
                    choices={unitTypes.filter((u) => followerTypes?.[parent.id]?.includes(u.id))}
                    url={`${listUrl}/${parent.id}/followers`}
                    currency={currency}
                    onClose={() => setParent(null)}
                />
            )}
        </AppLayout>
    );
}
