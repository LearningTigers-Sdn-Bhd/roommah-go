import { useForm } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

import type { UnitOption, UnitOwnerRow } from './types';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    actionUrl: string;
    units: UnitOption[];
    owners: UnitOwnerRow[];
    defaultFee: string;
    today: string;
};

type ShareDraft = { unit_owner_id: string; share_percent: string };

export function OwnershipPeriodDialog({ open, onOpenChange, actionUrl, units, owners, defaultFee, today }: Props) {
    const form = useForm<{
        unit_id: string;
        starts_on: string;
        management_fee_percent: string;
        shares: ShareDraft[];
    }>({
        unit_id: units[0] ? String(units[0].id) : '',
        starts_on: today,
        management_fee_percent: defaultFee,
        shares: [{ unit_owner_id: owners[0] ? String(owners[0].id) : '', share_percent: '100.00' }],
    });

    const unitItems = units.map((u) => ({ value: String(u.id), label: `${u.name} · ${u.unitTypeName}` }));
    const ownerItems = owners.map((o) => ({ value: String(o.id), label: o.name }));

    const updateShare = (idx: number, patch: Partial<ShareDraft>) => {
        const next = form.data.shares.map((s, i) => (i === idx ? { ...s, ...patch } : s));
        form.setData('shares', next);
    };

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({
            unit_id: Number(d.unit_id),
            starts_on: d.starts_on,
            management_fee_percent: d.management_fee_percent,
            shares: d.shares.map((s) => ({
                unit_owner_id: Number(s.unit_owner_id),
                share_percent: s.share_percent,
            })),
        }));
        form.post(actionUrl, {
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPopup className="max-w-xl">
                <DialogHeader>
                    <DialogTitle>Assign unit ownership</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
                    <DialogPanel className="flex flex-col gap-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label>Unit</Label>
                                <Select
                                    name="unit_id"
                                    items={unitItems}
                                    value={form.data.unit_id}
                                    onValueChange={(v) => form.setData('unit_id', v ?? '')}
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
                                {form.errors.unit_id && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.unit_id}</p>
                                )}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="period-starts-on">Starts on</Label>
                                <Input
                                    id="period-starts-on"
                                    type="date"
                                    value={form.data.starts_on}
                                    onChange={(e) => form.setData('starts_on', e.target.value)}
                                    required
                                />
                                {form.errors.starts_on && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.starts_on}</p>
                                )}
                            </div>
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="period-fee">Management fee (%)</Label>
                            <Input
                                id="period-fee"
                                value={form.data.management_fee_percent}
                                onChange={(e) => form.setData('management_fee_percent', e.target.value)}
                                className="tabular-nums"
                                required
                            />
                            {form.errors.management_fee_percent && (
                                <p className="text-sm text-destructive-foreground">
                                    {form.errors.management_fee_percent}
                                </p>
                            )}
                        </div>

                        <div className="flex flex-col gap-2">
                            <div className="flex items-center justify-between">
                                <Label>Ownership shares (must total 100.00%)</Label>
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="outline"
                                    onClick={() =>
                                        form.setData('shares', [
                                            ...form.data.shares,
                                            { unit_owner_id: owners[0] ? String(owners[0].id) : '', share_percent: '' },
                                        ])
                                    }
                                >
                                    <Plus className="size-3.5" aria-hidden="true" />
                                    Add co-owner
                                </Button>
                            </div>
                            {form.data.shares.map((share, idx) => (
                                <div key={idx} className="grid grid-cols-[1fr_7rem_auto] items-center gap-2">
                                    <Select
                                        name={`shares[${idx}].unit_owner_id`}
                                        items={ownerItems}
                                        value={share.unit_owner_id}
                                        onValueChange={(v) => updateShare(idx, { unit_owner_id: v ?? '' })}
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {ownerItems.map((it) => (
                                                <SelectItem key={it.value} value={it.value}>
                                                    {it.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    <Input
                                        aria-label="Share percent"
                                        value={share.share_percent}
                                        onChange={(e) => updateShare(idx, { share_percent: e.target.value })}
                                        placeholder="100.00"
                                        className="tabular-nums"
                                        required
                                    />
                                    <Button
                                        type="button"
                                        size="icon"
                                        variant="ghost"
                                        aria-label="Remove co-owner"
                                        disabled={form.data.shares.length === 1}
                                        onClick={() =>
                                            form.setData(
                                                'shares',
                                                form.data.shares.filter((_, i) => i !== idx),
                                            )
                                        }
                                    >
                                        <Trash2 className="size-4" aria-hidden="true" />
                                    </Button>
                                </div>
                            ))}
                            {form.errors.shares && (
                                <p className="text-sm text-destructive-foreground">{form.errors.shares}</p>
                            )}
                        </div>
                    </DialogPanel>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" loading={form.processing}>
                            Save ownership
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
