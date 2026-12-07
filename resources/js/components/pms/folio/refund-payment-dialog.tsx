import { Form } from '@inertiajs/react';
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
import type { PaymentMethodOption } from '@/types/pms';

type Props = {
    actionUrl: string;
    currency: string;
    defaultAmount: string;
    paymentMethod: string;
    canRefundOtherMethod: boolean;
    refundMethods: PaymentMethodOption[];
    title?: string;
    triggerLabel?: string;
};

export function RefundPaymentDialog({
    actionUrl,
    currency,
    defaultAmount,
    paymentMethod,
    canRefundOtherMethod,
    refundMethods,
    title = 'Refund payment',
    triggerLabel = 'Refund',
}: Props) {
    const [open, setOpen] = useState(false);
    const [targetMethodId, setTargetMethodId] = useState('');
    const [idempotencyKey, setIdempotencyKey] = useState(() => crypto.randomUUID());

    const showMethodPicker = canRefundOtherMethod && paymentMethod !== 'online' && refundMethods.length > 0;
    const methodOptions = [
        { value: '', label: 'Original payment method' },
        ...refundMethods.map((m) => ({ value: String(m.id), label: m.name })),
    ];

    function handleOpenChange(next: boolean) {
        if (next) {
            setIdempotencyKey(crypto.randomUUID());
        }
        setOpen(next);
    }

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogTrigger render={<Button size="sm" variant="ghost" />}>{triggerLabel}</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                    <DialogDescription>
                        {paymentMethod === 'online'
                            ? 'Submits a refund to Curlec. The folio line posts once Curlec confirms.'
                            : 'Posts a refund line and issues a sequential refund number.'}
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="refund-amount">Amount ({currency})</Label>
                                    <Input
                                        id="refund-amount"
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
                                {showMethodPicker && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Refund to</Label>
                                        <Select
                                            name="payment_method_id"
                                            items={methodOptions}
                                            value={targetMethodId}
                                            onValueChange={(v) => setTargetMethodId(v ?? '')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {methodOptions.map((opt) => (
                                                    <SelectItem key={opt.value || 'orig'} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.payment_method_id && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.payment_method_id}
                                            </p>
                                        )}
                                    </div>
                                )}
                                {targetMethodId !== '' && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="refund-reason">Reason (required for another method)</Label>
                                        <Input id="refund-reason" name="reason" required />
                                        {errors.reason && (
                                            <p className="text-sm text-destructive-foreground">{errors.reason}</p>
                                        )}
                                    </div>
                                )}
                                {paymentMethod !== 'online' && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="refund-reference">Reference (optional)</Label>
                                        <Input id="refund-reference" name="reference" />
                                    </div>
                                )}
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="refund-notes">Notes (optional)</Label>
                                    <Input id="refund-notes" name="notes" />
                                </div>
                                {errors.refund && (
                                    <p className="text-sm text-destructive-foreground">{errors.refund}</p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={processing}>
                                    Confirm refund
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
