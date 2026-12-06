import { useForm } from '@inertiajs/react';

import type { UnitOption } from '@/components/pms/owners/types';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

import { StayCostField, type CostStay } from './stay-cost-field';
import type { PropertyCostRow } from './types';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    actionUrl: string;
    method: 'post' | 'put';
    cost: PropertyCostRow | null;
    units: UnitOption[];
    stays: CostStay[];
    today: string;
    categoryOptions: EnumOption[];
    recurrenceOptions: EnumOption[];
    scopeOptions: EnumOption[];
    allocationOptions: EnumOption[];
};

export function PropertyCostDialog({
    open,
    onOpenChange,
    actionUrl,
    method,
    cost,
    units,
    stays,
    today,
    categoryOptions,
    recurrenceOptions,
    scopeOptions,
    allocationOptions,
}: Props) {
    const form = useForm({
        stay_id: cost?.stayId ?? (null as number | null),
        name: cost?.name ?? '',
        category: cost?.category ?? 'utilities',
        amount: cost?.amount ?? '',
        recurrence: cost?.recurrence ?? 'monthly',
        starts_on: cost?.startsOn ?? today,
        ends_on: cost?.endsOn ?? '',
        scope: cost?.scope ?? 'all_units',
        allocation: cost?.allocation ?? 'equally',
        notes: cost?.notes ?? '',
        unit_ids: cost?.unitIds ?? ([] as number[]),
    });

    const setStay = (stay?: CostStay) => {
        if (!stay) {
            form.setData('stay_id', null);
            return;
        }
        form.setData({
            ...form.data,
            stay_id: stay.id,
            recurrence: 'once',
            scope: 'chosen_units',
            unit_ids: [stay.unitId],
            category: ['cleaning', 'supplies'].includes(form.data.category) ? form.data.category : 'cleaning',
        });
    };

    const toggleUnit = (id: number) => {
        const next = form.data.unit_ids.includes(id)
            ? form.data.unit_ids.filter((x) => x !== id)
            : [...form.data.unit_ids, id];
        form.setData('unit_ids', next);
    };

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            ends_on: d.recurrence === 'monthly' && d.ends_on.trim() !== '' ? d.ends_on : null,
            notes: d.notes.trim() !== '' ? d.notes : null,
            unit_ids: d.scope === 'chosen_units' ? d.unit_ids : [],
        }));
        const opts = { onSuccess: () => onOpenChange(false) };
        if (method === 'put') {
            form.put(actionUrl, opts);
        } else {
            form.post(actionUrl, opts);
        }
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPopup className="max-w-xl">
                <DialogHeader>
                    <DialogTitle>{cost ? 'Edit property cost' : 'Add property cost'}</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
                    <DialogPanel className="flex flex-col gap-4">
                        <StayCostField
                            stays={stays}
                            value={form.data.stay_id}
                            onChange={setStay}
                            error={form.errors.stay_id}
                        />
                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="cost-name">Name</Label>
                                <Input
                                    id="cost-name"
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    required
                                />
                                {form.errors.name && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.name}</p>
                                )}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label>Category</Label>
                                <Select
                                    name="category"
                                    items={categoryOptions}
                                    value={form.data.category}
                                    onValueChange={(v) => form.setData('category', v ?? 'other')}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {categoryOptions.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="cost-amount">Amount</Label>
                                <Input
                                    id="cost-amount"
                                    value={form.data.amount}
                                    onChange={(e) => form.setData('amount', e.target.value)}
                                    className="tabular-nums"
                                    placeholder="0.00"
                                    required
                                />
                                {form.errors.amount && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.amount}</p>
                                )}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label>Recurrence</Label>
                                <Select
                                    name="recurrence"
                                    items={recurrenceOptions}
                                    value={form.data.recurrence}
                                    onValueChange={(v) => form.setData('recurrence', v ?? 'monthly')}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {recurrenceOptions.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="cost-starts-on">
                                    {form.data.recurrence === 'once' ? 'Date' : 'Starts on'}
                                </Label>
                                <Input
                                    id="cost-starts-on"
                                    type="date"
                                    value={form.data.starts_on}
                                    onChange={(e) => form.setData('starts_on', e.target.value)}
                                    required
                                />
                                {form.errors.starts_on && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.starts_on}</p>
                                )}
                            </div>
                            {form.data.recurrence === 'monthly' && (
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="cost-ends-on">Ends on (optional)</Label>
                                    <Input
                                        id="cost-ends-on"
                                        type="date"
                                        value={form.data.ends_on}
                                        onChange={(e) => form.setData('ends_on', e.target.value)}
                                    />
                                    {form.errors.ends_on && (
                                        <p className="text-sm text-destructive-foreground">{form.errors.ends_on}</p>
                                    )}
                                </div>
                            )}
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label>Applies to</Label>
                                <Select
                                    name="scope"
                                    items={scopeOptions}
                                    value={form.data.scope}
                                    onValueChange={(v) => form.setData('scope', v ?? 'all_units')}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {scopeOptions.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label>Split method</Label>
                                <Select
                                    name="allocation"
                                    items={allocationOptions}
                                    value={form.data.allocation}
                                    onValueChange={(v) => form.setData('allocation', v ?? 'equally')}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {allocationOptions.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        </div>

                        {form.data.scope === 'chosen_units' && (
                            <div className="flex flex-col gap-2">
                                <Label>Chosen units</Label>
                                <div className="grid max-h-36 grid-cols-2 gap-2 overflow-y-auto rounded-lg border p-3">
                                    {units.map((u) => (
                                        <label key={u.id} className="flex items-center gap-2 text-sm">
                                            <input
                                                type="checkbox"
                                                className="size-4 accent-primary"
                                                checked={form.data.unit_ids.includes(u.id)}
                                                onChange={() => toggleUnit(u.id)}
                                            />
                                            <span>{u.name}</span>
                                        </label>
                                    ))}
                                </div>
                                {form.errors.unit_ids && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.unit_ids}</p>
                                )}
                            </div>
                        )}

                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="cost-notes">Notes</Label>
                            <Input
                                id="cost-notes"
                                value={form.data.notes}
                                onChange={(e) => form.setData('notes', e.target.value)}
                            />
                        </div>
                    </DialogPanel>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" loading={form.processing}>
                            Save cost
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
