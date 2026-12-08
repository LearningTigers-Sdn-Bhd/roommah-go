import { Head, Link, useForm } from '@inertiajs/react';

import {
    InclusionRowEditor,
    type InclusionChargeItem,
    type InclusionMealPeriod,
    type InclusionRow,
} from '@/components/pms/rates/inclusion-row-editor';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    plan: { id: number; name: string };
    inclusions: InclusionRow[];
    chargeItems: InclusionChargeItem[];
    mealPeriods: InclusionMealPeriod[];
    chargingUnitOptions: EnumOption[];
    startsOnOptions: EnumOption[];
    endsOnOptions: EnumOption[];
    currency: string;
    url: string;
    listUrl: string;
};

export default function RatePlanInclusions({
    plan,
    inclusions,
    chargeItems,
    mealPeriods,
    chargingUnitOptions,
    startsOnOptions,
    endsOnOptions,
    currency,
    url,
    listUrl,
}: Props) {
    const form = useForm<{ inclusions: InclusionRow[] }>({ inclusions });
    const itemOptions = chargeItems.map((c) => ({ value: String(c.id), label: c.name }));
    const periodOptions = [
        { value: '', label: 'None (not a meal)' },
        ...mealPeriods.map((m) => ({ value: String(m.id), label: m.name })),
    ];

    function updateRow(index: number, patch: Partial<InclusionRow>) {
        form.setData(
            'inclusions',
            form.data.inclusions.map((row, i) => (i === index ? { ...row, ...patch } : row)),
        );
    }

    function addRow() {
        const first = chargeItems.find((c) => c.active) ?? chargeItems[0];
        form.setData('inclusions', [
            ...form.data.inclusions,
            {
                charge_item_id: first?.id ?? null,
                meal_period_id: null,
                charging_unit: first?.charging_unit ?? chargingUnitOptions[0]?.value ?? 'per_guest_night',
                quantity: 1,
                allocated_amount: first?.default_amount ?? '0.00',
                starts_on: startsOnOptions[0]?.value ?? 'arrival_day',
                ends_on: endsOnOptions[0]?.value ?? 'departure_day',
            },
        ]);
    }

    function moveRow(index: number, delta: number) {
        const next = index + delta;
        if (next < 0 || next >= form.data.inclusions.length) return;
        const copy = [...form.data.inclusions];
        [copy[index], copy[next]] = [copy[next], copy[index]];
        form.setData('inclusions', copy);
    }

    function removeRow(index: number) {
        form.setData(
            'inclusions',
            form.data.inclusions.filter((_, i) => i !== index),
        );
    }

    return (
        <AppLayout
            title={`${plan.name} · Inclusions`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} · Inclusions`} />
            <form
                className="flex flex-col gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(url);
                }}
            >
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between gap-2">
                        <CardTitle>Included items</CardTitle>
                        <Button type="button" variant="outline" size="sm" onClick={addRow}>
                            Add inclusion
                        </Button>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {form.data.inclusions.length === 0 && (
                            <p className="text-sm text-muted-foreground">No inclusions set for this rate plan.</p>
                        )}
                        {form.data.inclusions.map((row, i) => (
                            <InclusionRowEditor
                                key={i}
                                index={i}
                                row={row}
                                chargeItems={chargeItems}
                                mealPeriods={mealPeriods}
                                itemOptions={itemOptions}
                                periodOptions={periodOptions}
                                chargingUnitOptions={chargingUnitOptions}
                                startsOnOptions={startsOnOptions}
                                endsOnOptions={endsOnOptions}
                                currency={currency}
                                onUpdate={(patch) => updateRow(i, patch)}
                                onMove={(delta) => moveRow(i, delta)}
                                onRemove={() => removeRow(i)}
                            />
                        ))}
                    </CardContent>
                </Card>
                {Object.entries(form.errors).map(([field, message]) => (
                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                        {message}
                    </p>
                ))}
                <div>
                    <Button type="submit" loading={form.processing} disabled={form.processing}>
                        Save inclusions
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
