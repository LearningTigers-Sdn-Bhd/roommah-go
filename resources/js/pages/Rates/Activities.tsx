import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type ChargeItem = { id: number; name: string; active: boolean };
type ActivityRow = {
    id?: number | null;
    charge_item_id: number;
    name: string;
    day_offset: number;
    starts_at: string | null;
    ends_at: string | null;
    is_default_selected: boolean;
};

type Props = {
    plan: { id: number; name: string };
    activities: ActivityRow[];
    chargeItems: ChargeItem[];
    url: string;
    listUrl: string;
};

export default function RatePlanActivities({ plan, activities, chargeItems, url, listUrl }: Props) {
    const form = useForm<{ activities: ActivityRow[] }>({ activities });
    const itemOptions = chargeItems.map((c) => ({ value: String(c.id), label: c.name }));

    function addRow() {
        const first = chargeItems.find((c) => c.active) ?? chargeItems[0];
        if (!first) return;
        form.setData('activities', [
            ...form.data.activities,
            {
                charge_item_id: first.id,
                name: first.name,
                day_offset: 0,
                starts_at: null,
                ends_at: null,
                is_default_selected: true,
            },
        ]);
    }

    function updateRow(index: number, patch: Partial<ActivityRow>) {
        form.setData(
            'activities',
            form.data.activities.map((row, i) => (i === index ? { ...row, ...patch } : row)),
        );
    }

    function moveRow(index: number, delta: number) {
        const next = index + delta;
        if (next < 0 || next >= form.data.activities.length) return;
        const copy = [...form.data.activities];
        [copy[index], copy[next]] = [copy[next], copy[index]];
        form.setData('activities', copy);
    }

    function removeRow(index: number) {
        form.setData(
            'activities',
            form.data.activities.filter((_, i) => i !== index),
        );
    }

    return (
        <AppLayout
            title={`${plan.name} · Activities`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} · Activities`} />
            <form
                className="flex flex-col gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(url);
                }}
            >
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between gap-2">
                        <CardTitle>Included activities</CardTitle>
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            onClick={addRow}
                            disabled={chargeItems.length === 0}
                        >
                            Add activity
                        </Button>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {form.data.activities.length === 0 && (
                            <p className="text-sm text-muted-foreground">No package activities configured.</p>
                        )}
                        {form.data.activities.map((row, i) => (
                            <div key={i} className="grid gap-3 rounded-md border p-4 sm:grid-cols-3">
                                <div className="grid gap-1.5">
                                    <Label htmlFor={`act-item-${i}`}>Charge item</Label>
                                    <Select
                                        name={`act-item-${i}`}
                                        items={itemOptions}
                                        value={String(row.charge_item_id)}
                                        onValueChange={(v) => {
                                            const item = chargeItems.find((c) => String(c.id) === v);
                                            if (item) {
                                                updateRow(i, {
                                                    charge_item_id: item.id,
                                                    name: row.name || item.name,
                                                });
                                            }
                                        }}
                                    >
                                        <SelectTrigger id={`act-item-${i}`}>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {itemOptions.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                <Label className="grid gap-1.5">
                                    Activity name
                                    <Input
                                        value={row.name}
                                        onChange={(e) => updateRow(i, { name: e.target.value })}
                                        required
                                        maxLength={150}
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Stay day (0 = arrival day)
                                    <Input
                                        type="number"
                                        min={0}
                                        max={60}
                                        value={row.day_offset}
                                        onChange={(e) => updateRow(i, { day_offset: Number(e.target.value) || 0 })}
                                        required
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Starts at
                                    <Input
                                        type="time"
                                        value={row.starts_at ?? ''}
                                        onChange={(e) => updateRow(i, { starts_at: e.target.value || null })}
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Ends at
                                    <Input
                                        type="time"
                                        value={row.ends_at ?? ''}
                                        onChange={(e) => updateRow(i, { ends_at: e.target.value || null })}
                                    />
                                </Label>
                                <Label className="flex items-center gap-2 self-end pb-2">
                                    <input
                                        type="checkbox"
                                        checked={row.is_default_selected}
                                        onChange={(e) => updateRow(i, { is_default_selected: e.target.checked })}
                                    />
                                    Pre-tick when booking
                                </Label>
                                <div className="flex flex-wrap gap-2 sm:col-span-3">
                                    <Button type="button" size="sm" variant="ghost" onClick={() => moveRow(i, -1)}>
                                        Move up
                                    </Button>
                                    <Button type="button" size="sm" variant="ghost" onClick={() => moveRow(i, 1)}>
                                        Move down
                                    </Button>
                                    <Button type="button" size="sm" variant="ghost" onClick={() => removeRow(i)}>
                                        Remove
                                    </Button>
                                </div>
                            </div>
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
                        Save activities
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
