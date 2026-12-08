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

export function CreditNoteDialog({
    url,
    currency,
    balance,
    credits,
}: {
    url: string;
    currency: string;
    balance: string;
    credits: string[];
}) {
    const [open, setOpen] = useState(false);
    const canSubmit = Number(balance) > 0;
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" />}>Issue credit note</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Issue credit note</DialogTitle>
                    <DialogDescription>
                        {canSubmit
                            ? `Credit up to ${currency} ${balance}.`
                            : credits.length
                              ? `Credited in full by ${credits.join(', ')}. Nothing is left to credit.`
                              : 'This invoice has no balance left to credit.'}
                    </DialogDescription>
                </DialogHeader>
                <Form action={url} method="post" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            {canSubmit && (
                                <DialogPanel className="flex flex-col gap-4">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="credit-amount">Amount ({currency})</Label>
                                        <Input
                                            id="credit-amount"
                                            name="amount"
                                            inputMode="decimal"
                                            defaultValue={balance}
                                            required
                                        />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="credit-reason">Reason</Label>
                                        <Input id="credit-reason" name="reason" required />
                                    </div>
                                    {Object.values(errors).map((error) => (
                                        <p key={error} role="alert" className="text-sm text-destructive">
                                            {error}
                                        </p>
                                    ))}
                                </DialogPanel>
                            )}
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>
                                    {canSubmit ? 'Cancel' : 'Close'}
                                </DialogClose>
                                {canSubmit && (
                                    <Button type="submit" loading={processing}>
                                        Issue credit note
                                    </Button>
                                )}
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
