import { useForm } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';
import type { FacilityBookedBy, FacilityKind } from './types';

type Props = {
    kind: FacilityKind;
    actionUrl: string;
    currency: string;
    bookedByOptions: EnumOption[];
    rateBasisOptions: Record<FacilityBookedBy, EnumOption[]>;
};

export function FacilityFormDialog({ kind, actionUrl, currency, bookedByOptions, rateBasisOptions }: Props) {
    const [open, setOpen] = useState(false);
    const isActivity = kind === 'activity';
    const form = useForm({
        name: '',
        booked_by: (isActivity ? 'person' : 'item') as FacilityBookedBy,
        capacity: isActivity ? 12 : 1,
        rate_basis: isActivity ? 'each' : 'day',
        charge_by_hand: false,
        default_amount: '',
        private_amount: '',
        needs_guide: false,
        needs_boat: false,
        active: true,
    });

    const basisItems = rateBasisOptions[form.data.booked_by] ?? [];
    const errors = form.errors as Record<string, string | undefined>;

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((data) => ({
            ...data,
            default_amount: data.charge_by_hand || data.default_amount === '' ? null : data.default_amount,
            private_amount: data.booked_by === 'person' && data.private_amount !== '' ? data.private_amount : null,
        }));
        form.post(actionUrl, {
            onSuccess: () => {
                setOpen(false);
                form.reset();
            },
        });
    }

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" />}>
                <Plus className="size-4" aria-hidden="true" />
                {isActivity ? 'Add activity' : 'Add facility'}
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{isActivity ? 'Add activity' : 'Add facility'}</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex flex-col">
                    <DialogPanel className="flex flex-col gap-4">
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="fac-name">Name</Label>
                            <Input
                                id="fac-name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                placeholder={isActivity ? 'e.g. River Safari' : 'e.g. Riverside Hall'}
                                required
                            />
                            {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="fac-booked-by">Booked by</Label>
                                <Select
                                    name="booked_by"
                                    items={bookedByOptions}
                                    value={form.data.booked_by}
                                    onValueChange={(v) => v && form.setData('booked_by', v as FacilityBookedBy)}
                                >
                                    <SelectTrigger id="fac-booked-by">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {bookedByOptions.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="fac-capacity">
                                    How many ({form.data.booked_by === 'person' ? 'people' : 'items'})
                                </Label>
                                <Input
                                    id="fac-capacity"
                                    type="number"
                                    min={1}
                                    max={9999}
                                    value={form.data.capacity}
                                    onChange={(e) => form.setData('capacity', Number(e.target.value))}
                                    required
                                />
                            </div>
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="fac-rate">Rate ({currency})</Label>
                                <Input
                                    id="fac-rate"
                                    type="number"
                                    step="0.01"
                                    min="0"
                                    disabled={form.data.charge_by_hand}
                                    value={form.data.default_amount}
                                    onChange={(e) => form.setData('default_amount', e.target.value)}
                                    placeholder="e.g. 1500.00"
                                />
                                {errors.default_amount && (
                                    <p className="text-xs text-destructive">{errors.default_amount}</p>
                                )}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="fac-basis">Per</Label>
                                <Select
                                    name="rate_basis"
                                    items={basisItems}
                                    value={form.data.rate_basis}
                                    onValueChange={(v) => v && form.setData('rate_basis', v)}
                                >
                                    <SelectTrigger id="fac-basis">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {basisItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        </div>
                        <Label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.charge_by_hand}
                                onChange={(e) => form.setData('charge_by_hand', e.target.checked)}
                            />
                            Charge by hand
                        </Label>
                        {form.data.booked_by === 'person' && (
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="fac-private">Private price ({currency}, optional)</Label>
                                <Input
                                    id="fac-private"
                                    type="number"
                                    step="0.01"
                                    min="0"
                                    value={form.data.private_amount}
                                    onChange={(e) => form.setData('private_amount', e.target.value)}
                                    placeholder="e.g. 700.00"
                                />
                            </div>
                        )}
                        {isActivity && (
                            <div className="flex flex-wrap gap-4">
                                <Label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        checked={form.data.needs_guide}
                                        onChange={(e) => form.setData('needs_guide', e.target.checked)}
                                    />
                                    Needs a guide
                                </Label>
                                <Label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        checked={form.data.needs_boat}
                                        onChange={(e) => form.setData('needs_boat', e.target.checked)}
                                    />
                                    Needs a boat
                                </Label>
                            </div>
                        )}
                        <Label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.active}
                                onChange={(e) => form.setData('active', e.target.checked)}
                            />
                            Available
                        </Label>
                        {errors.facility && (
                            <p role="alert" className="text-xs text-destructive">
                                {errors.facility}
                            </p>
                        )}
                    </DialogPanel>
                    <DialogFooter>
                        <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                        <Button type="submit" loading={form.processing}>
                            Save
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
