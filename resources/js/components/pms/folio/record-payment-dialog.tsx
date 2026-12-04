import { Form } from '@inertiajs/react';
import { Banknote } from 'lucide-react';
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
import type { EnumOption } from '@/types/pms';

type Props = {
    actionUrl: string;
    currency: string;
    defaultAmount: string;
    businessDate: string;
    purposes: EnumOption[];
};

export function RecordPaymentDialog({ actionUrl, currency, defaultAmount, businessDate, purposes }: Props) {
    const [open, setOpen] = useState(false);
    const [purpose, setPurpose] = useState(purposes[0]?.value ?? 'settlement');
    const [idempotencyKey, setIdempotencyKey] = useState(() => crypto.randomUUID());

    function handleOpenChange(next: boolean) {
        if (next) {
            setIdempotencyKey(crypto.randomUUID());
        }
        setOpen(next);
    }

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogTrigger render={<Button variant="outline" />}>
                <Banknote className="size-4" />
                Record cash payment
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Record cash payment</DialogTitle>
                    <DialogDescription>
                        Manual cash payment only. Posts a negative payment line and issues a receipt number.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                                <div className="flex flex-col gap-1.5">
                                    <Label>Purpose</Label>
                                    <Select
                                        name="purpose"
                                        items={purposes}
                                        value={purpose}
                                        onValueChange={(v) => setPurpose(v ?? 'settlement')}
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {purposes.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    {errors.purpose && (
                                        <p className="text-sm text-destructive-foreground">{errors.purpose}</p>
                                    )}
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="payment-amount">Amount ({currency})</Label>
                                        <Input
                                            id="payment-amount"
                                            name="amount"
                                            type="text"
                                            inputMode="decimal"
                                            defaultValue={defaultAmount}
                                            required
                                        />
                                        {errors.amount && (
                                            <p className="text-sm text-destructive-foreground">{errors.amount}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="payment-received-on">Received on</Label>
                                        <Input
                                            id="payment-received-on"
                                            name="received_on"
                                            type="date"
                                            defaultValue={businessDate}
                                            max={businessDate}
                                            required
                                        />
                                        {errors.received_on && (
                                            <p className="text-sm text-destructive-foreground">{errors.received_on}</p>
                                        )}
                                    </div>
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="payment-reference">Reference (optional)</Label>
                                    <Input
                                        id="payment-reference"
                                        name="reference"
                                        placeholder="Receipt slip or desk note"
                                    />
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="payment-notes">Notes (optional)</Label>
                                    <Input id="payment-notes" name="notes" placeholder="Optional staff note" />
                                </div>
                                {errors.payment && (
                                    <p className="text-sm text-destructive-foreground">{errors.payment}</p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={processing}>
                                    Record cash payment
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
