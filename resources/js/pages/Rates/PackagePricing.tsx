import { Head, Link, useForm } from '@inertiajs/react';

import {
    PackagePriceGroupCard,
    type PackageAgeGroup,
    type PackagePriceRow,
} from '@/components/pms/rates/package-price-group-card';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type UnitType = { id: number; name: string };

type Props = {
    plan: {
        id: number;
        name: string;
        fixed_nights: number | null;
        package_unit: string | null;
        parent_rate_plan_id: number | null;
    };
    prices: PackagePriceRow[];
    weekdays: string[];
    weekdayOptions: EnumOption[];
    unitTypes: UnitType[];
    ageGroups: PackageAgeGroup[];
    nightsLockedReason?: string;
    currency: string;
    url: string;
    derivationUrl: string;
    listUrl: string;
};

export default function PackagePricing({
    plan,
    prices,
    weekdays,
    weekdayOptions,
    unitTypes,
    ageGroups,
    nightsLockedReason,
    currency,
    url,
    derivationUrl,
    listUrl,
}: Props) {
    const isDayPkg = plan.fixed_nights === 0;
    const isDerived = !!plan.parent_rate_plan_id;
    const form = useForm({
        prices: prices.map((p) => ({ ...p, child_amounts: p.child_amounts ?? [] })),
        weekdays: weekdays.length > 0 ? weekdays : weekdayOptions.map((o) => o.value),
    });

    function toggleWeekday(day: string) {
        const next = form.data.weekdays.includes(day)
            ? form.data.weekdays.filter((d) => d !== day)
            : [...form.data.weekdays, day];
        form.setData('weekdays', next);
    }

    function addRow(unitTypeId: number | null) {
        form.setData('prices', [
            ...form.data.prices,
            {
                unit_type_id: unitTypeId,
                arrival_from: '',
                arrival_to: '',
                min_pax: null,
                max_pax: null,
                amount: '0.00',
                child_amounts: [],
            },
        ]);
    }

    function updateRow(index: number, patch: Partial<PackagePriceRow>) {
        form.setData(
            'prices',
            form.data.prices.map((row, i) => (i === index ? { ...row, ...patch } : row)),
        );
    }

    function updateChild(index: number, ageGroupId: number, amount: string) {
        const row = form.data.prices[index];
        const rest = row.child_amounts.filter((c) => c.age_group_id !== ageGroupId);
        const next = amount.trim() === '' ? rest : [...rest, { age_group_id: ageGroupId, amount }];
        updateRow(index, { child_amounts: next });
    }

    function removeRow(index: number) {
        form.setData(
            'prices',
            form.data.prices.filter((_, i) => i !== index),
        );
    }

    const groups = isDayPkg
        ? [{ id: null as number | null, name: 'Tour (no room)' }]
        : unitTypes.map((u) => ({ id: u.id as number | null, name: u.name }));

    return (
        <AppLayout
            title={`${plan.name} · Package pricing`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} · Package pricing`} />
            {isDerived ? (
                <Card>
                    <CardHeader>
                        <CardTitle>Derived package</CardTitle>
                        <CardDescription>
                            This package follows a parent package by percentage. Change its rule on the Pricing page.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Link href={derivationUrl} className={buttonVariants({ variant: 'outline' })}>
                            Open pricing rules
                        </Link>
                    </CardContent>
                </Card>
            ) : (
                <form
                    className="flex flex-col gap-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform((data) => ({
                            weekdays: data.weekdays,
                            prices: data.prices.map((row) => ({
                                ...row,
                                child_amounts: Object.fromEntries(
                                    row.child_amounts
                                        .filter((c) => c.amount.trim() !== '')
                                        .map((c) => [String(c.age_group_id), c.amount]),
                                ),
                            })),
                        }));
                        form.put(url);
                    }}
                >
                    {nightsLockedReason && <p className="text-sm text-muted-foreground">{nightsLockedReason}</p>}
                    <Card>
                        <CardHeader>
                            <CardTitle>Arrival weekdays</CardTitle>
                            <CardDescription>Select which arrival days this package accepts.</CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-wrap gap-3">
                            {weekdayOptions.map((opt) => (
                                <Label key={opt.value} className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={form.data.weekdays.includes(opt.value)}
                                        onChange={() => toggleWeekday(opt.value)}
                                    />
                                    {opt.label}
                                </Label>
                            ))}
                        </CardContent>
                    </Card>

                    {groups.map((grp) => (
                        <PackagePriceGroupCard
                            key={String(grp.id)}
                            groupId={grp.id}
                            groupName={grp.name}
                            rows={form.data.prices
                                .map((row, idx) => ({ row, idx }))
                                .filter(({ row }) => row.unit_type_id === grp.id)}
                            showChildAmounts={plan.package_unit === 'per_guest'}
                            ageGroups={ageGroups}
                            currency={currency}
                            onAdd={addRow}
                            onUpdate={updateRow}
                            onUpdateChild={updateChild}
                            onRemove={removeRow}
                        />
                    ))}

                    {Object.entries(form.errors).map(([field, message]) => (
                        <p key={field} role="alert" className="text-sm text-destructive-foreground">
                            {message}
                        </p>
                    ))}
                    <div>
                        <Button type="submit" loading={form.processing} disabled={form.processing}>
                            Save package pricing
                        </Button>
                    </div>
                </form>
            )}
        </AppLayout>
    );
}
