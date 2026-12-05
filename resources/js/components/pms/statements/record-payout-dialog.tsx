import { useForm } from '@inertiajs/react';
import { useMemo } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    actionUrl: string;
    currency: string;
    remainingAmount: string;
    today: string;
    methodOptions: EnumOption[];
};

export function RecordPayoutDialog({
    open,
    onOpenChange,
    actionUrl,
    currency,
    remainingAmount,
    today,
    methodOptions,
}: Props) {
    const idempotencyKey = useMemo(
        () => (typeof crypto !== 'undefined' && crypto.randomUUID ? crypto.randomUUID() : `payout-${Date.now()}`),
        [],
    );

    const form = useForm({
        amount: remainingAmount,
        paid_on: today,
        method: 'bank_transfer',
        reference: '',
        notes: '',
        idempotency_key: idempotencyKey,
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.post(actionUrl, { onSuccess: () => onOpenChange(false) });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPopup className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Record owner payout</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
                    <DialogPanel className="flex flex-col gap-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="payout-amount">Amount ({currency})</Label>
                                <Input
                                    id="payout-amount"
                                    value={form.data.amount}
                                    onChange={(e) => form.setData('amount', e.target.value)}
                                    className="tabular-nums"
                                    required
                                />
                                {form.errors.amount && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.amount}</p>
                                )}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="payout-paid-on">Paid on</Label>
                                <Input
                                    id="payout-paid-on"
                                    type="date"
                                    value={form.data.paid_on}
                                    onChange={(e) => form.setData('paid_on', e.target.value)}
                                    required
                                />
                                {form.errors.paid_on && (
                                    <p className="text-sm text-destructive-foreground">{form.errors.paid_on}</p>
                                )}
                            </div>
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <Label>Method</Label>
                            <Select
                                name="method"
                                items={methodOptions}
                                value={form.data.method}
                                onValueChange={(v) => form.setData('method', v ?? 'bank_transfer')}
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {methodOptions.map((o) => (
                                        <SelectItem key={o.value} value={o.value}>
                                            {o.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="payout-reference">Bank reference (optional)</Label>
                            <Input
                                id="payout-reference"
                                value={form.data.reference}
                                onChange={(e) => form.setData('reference', e.target.value)}
                            />
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="payout-notes">Notes (optional)</Label>
                            <Input
                                id="payout-notes"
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
                            Record payout
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
