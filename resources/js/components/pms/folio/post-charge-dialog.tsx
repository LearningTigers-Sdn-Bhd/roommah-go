import { Form } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { ChargeItemOption } from '@/types/pms';

type Props = {
    actionUrl: string;
    currency: string;
    businessDate: string;
    chargeItems: ChargeItemOption[];
};

export function PostChargeDialog({ actionUrl, currency, businessDate, chargeItems }: Props) {
    const [open, setOpen] = useState(false);
    const [itemId, setItemId] = useState('');
    const [description, setDescription] = useState('');
    const [unitAmount, setUnitAmount] = useState('');
    const [idempotencyKey, setIdempotencyKey] = useState(() => `manual:${crypto.randomUUID()}`);

    const selectOptions = [
        { value: '', label: 'Custom charge' },
        ...chargeItems.map((it) => ({ value: String(it.id), label: it.name })),
    ];

    function handleOpenChange(next: boolean) {
        if (next) {
            setIdempotencyKey(`manual:${crypto.randomUUID()}`);
        }
        setOpen(next);
    }

    function handleItemChange(val: string | null) {
        const nextVal = val ?? '';
        setItemId(nextVal);
        const found = chargeItems.find((it) => String(it.id) === nextVal);
        if (found) {
            setDescription(found.name);
            if (found.defaultAmount) {
                setUnitAmount(found.defaultAmount);
            }
        }
    }

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogTrigger render={<Button variant="outline" />}>
                <Plus className="size-4" />
                Post charge
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Post manual charge</DialogTitle>
                    <DialogDescription>
                        Posts a charge and applicable property taxes to this folio on {businessDate}.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                                {chargeItems.length > 0 && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Charge item (optional)</Label>
                                        <Select
                                            name="charge_item_id"
                                            items={selectOptions}
                                            value={itemId}
                                            onValueChange={handleItemChange}
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {selectOptions.map((opt) => (
                                                    <SelectItem key={opt.value || 'custom'} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                )}
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="charge-description">Description</Label>
                                    <Input
                                        id="charge-description"
                                        name="description"
                                        value={description}
                                        onChange={(e) => setDescription(e.target.value)}
                                        placeholder="Extra cleaning, late checkout, laundry"
                                        required={!itemId}
                                    />
                                    {errors.description && (
                                        <p className="text-sm text-destructive-foreground">{errors.description}</p>
                                    )}
                                </div>
                                <div className="grid gap-4 sm:grid-cols-3">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="charge-quantity">Qty</Label>
                                        <Input
                                            id="charge-quantity"
                                            name="quantity"
                                            type="number"
                                            min={1}
                                            max={999}
                                            defaultValue="1"
                                            required
                                        />
                                        {errors.quantity && (
                                            <p className="text-sm text-destructive-foreground">{errors.quantity}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="charge-unit-amount">Unit amount ({currency})</Label>
                                        <Input
                                            id="charge-unit-amount"
                                            name="unit_amount"
                                            type="text"
                                            inputMode="decimal"
                                            value={unitAmount}
                                            onChange={(e) => setUnitAmount(e.target.value)}
                                            required
                                        />
                                        {errors.unit_amount && (
                                            <p className="text-sm text-destructive-foreground">{errors.unit_amount}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="charge-service-date">Service date</Label>
                                        <Input
                                            id="charge-service-date"
                                            name="service_date"
                                            type="date"
                                            defaultValue={businessDate}
                                            max={businessDate}
                                            required
                                        />
                                        {errors.service_date && (
                                            <p className="text-sm text-destructive-foreground">{errors.service_date}</p>
                                        )}
                                    </div>
                                </div>
                                {errors.charge && (
                                    <p className="text-sm text-destructive-foreground">{errors.charge}</p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={processing}>
                                    Post charge
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
