import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type LodgeOption = {
    id: number;
    code: string;
    name: string;
    isSeller: boolean;
    plans: EnumOption[];
};

type LegRow = {
    property_id: number | null;
    partner_rate_plan_id: number | null;
    third_party_name: string | null;
    default_nights: number;
};

type Props = {
    plan: { id: number; name: string; fixed_nights: number | null };
    legs: {
        leg_property_id: number | null;
        partner_rate_plan_id: number | null;
        third_party_name: string | null;
        default_nights: number;
    }[];
    lodges: LodgeOption[];
    url: string;
    listUrl: string;
};

export default function RatePlanItinerary({ plan, legs, lodges, url, listUrl }: Props) {
    const form = useForm<{ legs: LegRow[] }>({
        legs: legs.map((l) => ({
            property_id: l.leg_property_id,
            partner_rate_plan_id: l.partner_rate_plan_id,
            third_party_name: l.third_party_name,
            default_nights: l.default_nights,
        })),
    });

    const stayAtOptions = [
        ...lodges.map((l) => ({ value: String(l.id), label: l.isSeller ? `${l.name} (this property)` : l.name })),
        { value: 'external', label: 'Another hotel (third party)' },
    ];

    function addLeg() {
        const current = lodges.find((l) => l.isSeller);
        form.setData('legs', [
            ...form.data.legs,
            {
                property_id: plan.fixed_nights === 0 ? null : (current?.id ?? null),
                partner_rate_plan_id: null,
                third_party_name: plan.fixed_nights === 0 ? '' : null,
                default_nights: 1,
            },
        ]);
    }

    function updateLeg(index: number, patch: Partial<LegRow>) {
        form.setData(
            'legs',
            form.data.legs.map((row, i) => (i === index ? { ...row, ...patch } : row)),
        );
    }

    function moveLeg(index: number, delta: number) {
        const next = index + delta;
        if (next < 0 || next >= form.data.legs.length) return;
        const copy = [...form.data.legs];
        [copy[index], copy[next]] = [copy[next], copy[index]];
        form.setData('legs', copy);
    }

    function removeLeg(index: number) {
        form.setData(
            'legs',
            form.data.legs.filter((_, i) => i !== index),
        );
    }

    return (
        <AppLayout
            title={`${plan.name} · Itinerary`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} · Itinerary`} />
            <form
                className="flex flex-col gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(url);
                }}
            >
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between gap-2">
                        <div>
                            <CardTitle>Package itinerary</CardTitle>
                            <CardDescription>
                                List each stay stop in order. Leave empty for a single-property package.
                            </CardDescription>
                        </div>
                        <Button type="button" size="sm" variant="outline" onClick={addLeg}>
                            Add stay
                        </Button>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {form.data.legs.length === 0 && (
                            <p className="text-sm text-muted-foreground">No multi-property itinerary set.</p>
                        )}
                        {form.data.legs.map((leg, i) => {
                            const lodge = lodges.find((l) => l.id === leg.property_id);
                            const compOptions = lodge?.plans ?? [];
                            return (
                                <div key={i} className="grid gap-3 rounded-md border p-4 sm:grid-cols-3">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor={`stay-at-${i}`}>Stay at</Label>
                                        <Select
                                            name={`stay-at-${i}`}
                                            items={stayAtOptions}
                                            value={leg.property_id ? String(leg.property_id) : 'external'}
                                            onValueChange={(v) => {
                                                if (v === 'external') {
                                                    updateLeg(i, {
                                                        property_id: null,
                                                        partner_rate_plan_id: null,
                                                        third_party_name: leg.third_party_name ?? '',
                                                    });
                                                } else if (v) {
                                                    const chosen = lodges.find((l) => String(l.id) === v);
                                                    updateLeg(i, {
                                                        property_id: chosen?.id ?? null,
                                                        partner_rate_plan_id: chosen?.isSeller
                                                            ? null
                                                            : chosen?.plans[0]
                                                              ? Number(chosen.plans[0].value)
                                                              : null,
                                                        third_party_name: null,
                                                    });
                                                }
                                            }}
                                        >
                                            <SelectTrigger id={`stay-at-${i}`}>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {stayAtOptions.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                    {leg.property_id === null ? (
                                        <Label className="grid gap-1.5">
                                            Hotel name
                                            <Input
                                                value={leg.third_party_name ?? ''}
                                                onChange={(e) => updateLeg(i, { third_party_name: e.target.value })}
                                                required
                                                maxLength={120}
                                            />
                                        </Label>
                                    ) : lodge && !lodge.isSeller ? (
                                        <div className="grid gap-1.5">
                                            <Label htmlFor={`comp-plan-${i}`}>Complimentary plan</Label>
                                            <Select
                                                name={`comp-plan-${i}`}
                                                items={compOptions}
                                                value={leg.partner_rate_plan_id ? String(leg.partner_rate_plan_id) : ''}
                                                onValueChange={(v) =>
                                                    updateLeg(i, { partner_rate_plan_id: v ? Number(v) : null })
                                                }
                                            >
                                                <SelectTrigger id={`comp-plan-${i}`}>
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectPopup>
                                                    {compOptions.map((o) => (
                                                        <SelectItem key={o.value} value={o.value}>
                                                            {o.label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectPopup>
                                            </Select>
                                        </div>
                                    ) : (
                                        <div className="flex items-end pb-2 text-sm text-muted-foreground">
                                            Uses this package rate plan
                                        </div>
                                    )}
                                    <Label className="grid gap-1.5">
                                        Default nights
                                        <Input
                                            type="number"
                                            min={1}
                                            max={30}
                                            value={leg.default_nights}
                                            onChange={(e) =>
                                                updateLeg(i, { default_nights: Number(e.target.value) || 1 })
                                            }
                                            required
                                        />
                                    </Label>
                                    <div className="flex flex-wrap gap-2 sm:col-span-3">
                                        <Button type="button" size="sm" variant="ghost" onClick={() => moveLeg(i, -1)}>
                                            Move up
                                        </Button>
                                        <Button type="button" size="sm" variant="ghost" onClick={() => moveLeg(i, 1)}>
                                            Move down
                                        </Button>
                                        <Button type="button" size="sm" variant="ghost" onClick={() => removeLeg(i)}>
                                            Remove
                                        </Button>
                                    </div>
                                </div>
                            );
                        })}
                    </CardContent>
                </Card>
                {Object.entries(form.errors).map(([field, message]) => (
                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                        {message}
                    </p>
                ))}
                <div>
                    <Button type="submit" loading={form.processing} disabled={form.processing}>
                        Save itinerary
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
