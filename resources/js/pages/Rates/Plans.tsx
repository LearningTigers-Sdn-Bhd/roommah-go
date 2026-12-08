import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { DayUseRateForm, type DayUsePlan } from '@/components/pms/rates/day-use-rate-form';
import { DerivedRateCreate } from '@/components/pms/rates/derived-rate-create';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface RatePlanRow extends DayUsePlan {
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
    dayUseBasis: { value: string; label: string };
    unitTypes: { id: number; name: string; sell_unit?: 'unit' | 'bed' }[];
    followerTypes: Record<number, number[]> | null;
    listUrl: string;
    currency: string;
    canManage: boolean;
};

export default function RatePlans({
    plans,
    unitTypes,
    followerTypes,
    listUrl,
    currency,
    canManage,
    today,
    dayUseBasis,
}: Props) {
    const [dayUseForm, setDayUseForm] = useState<{ plan?: RatePlanRow; pricing?: boolean } | null>(null);
    const [parent, setParent] = useState<RatePlanRow | null>(null);
    return (
        <AppLayout title="Rate plans">
            <Head title="Rate plans" />
            <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                    <CardTitle>Rate plans</CardTitle>
                    {canManage && <Button onClick={() => setDayUseForm({})}>New day-use plan</Button>}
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
                                        {plan.pricing_basis === dayUseBasis.value
                                            ? 'By duration'
                                            : plan.parent_rate_plan_id
                                              ? `Follows ${plans.find((p) => p.id === plan.parent_rate_plan_id)?.name ?? 'base plan'} · ${plan.derivation_value}${plan.derivation === 'percent' ? '%' : ` ${currency}`}`
                                              : plan.nightly_rate}
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant={plan.archived_at || !plan.active ? 'secondary' : 'success'}>
                                            {plan.archived_at || !plan.active ? 'Archived' : 'Active'}
                                        </Badge>
                                    </TableCell>
                                    {canManage && (
                                        <TableCell>
                                            {plan.active &&
                                            !plan.archived_at &&
                                            plan.pricing_basis === dayUseBasis.value ? (
                                                <div className="flex gap-1">
                                                    <Button
                                                        size="sm"
                                                        variant="ghost"
                                                        onClick={() => setDayUseForm({ plan })}
                                                    >
                                                        Details
                                                    </Button>
                                                    <Button
                                                        size="sm"
                                                        variant="ghost"
                                                        onClick={() => setDayUseForm({ plan, pricing: true })}
                                                    >
                                                        Hour prices
                                                    </Button>
                                                </div>
                                            ) : plan.active && !plan.archived_at ? (
                                                <div className="flex flex-wrap gap-1">
                                                    <Link
                                                        href={`${listUrl}/${plan.id}/derivation`}
                                                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                                                    >
                                                        Pricing
                                                    </Link>
                                                    <Link
                                                        href={`${listUrl}/${plan.id}/companies`}
                                                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                                                    >
                                                        Companies
                                                    </Link>
                                                    {plan.pricing_basis === 'per_guest' &&
                                                        !plan.parent_rate_plan_id && (
                                                            <Link
                                                                href={`${listUrl}/${plan.id}/child-prices`}
                                                                className={buttonVariants({
                                                                    size: 'sm',
                                                                    variant: 'ghost',
                                                                })}
                                                            >
                                                                Child prices
                                                            </Link>
                                                        )}
                                                    {!!followerTypes?.[plan.id]?.length && (
                                                        <Button
                                                            size="sm"
                                                            variant="ghost"
                                                            onClick={() => setParent(plan)}
                                                        >
                                                            Create derived plan
                                                        </Button>
                                                    )}
                                                </div>
                                            ) : (
                                                <Form action={`${listUrl}/${plan.id}/archives`} method="delete">
                                                    {({ errors }) => (
                                                        <>
                                                            <Button type="submit" size="sm" variant="ghost">
                                                                Restore
                                                            </Button>
                                                            {errors.plan && (
                                                                <p
                                                                    role="alert"
                                                                    className="text-sm text-destructive-foreground"
                                                                >
                                                                    {errors.plan}
                                                                </p>
                                                            )}
                                                        </>
                                                    )}
                                                </Form>
                                            )}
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
