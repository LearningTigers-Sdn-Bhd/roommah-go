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

type Props = {
    actionUrl: string;
};

export function VoidPaymentDialog({ actionUrl }: Props) {
    const [open, setOpen] = useState(false);
    const [idempotencyKey, setIdempotencyKey] = useState(() => crypto.randomUUID());

    function handleOpenChange(next: boolean) {
        if (next) {
            setIdempotencyKey(crypto.randomUUID());
        }
        setOpen(next);
    }

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogTrigger render={<Button size="sm" variant="ghost" />}>Void</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Void payment</DialogTitle>
                    <DialogDescription>
                        Voids the entire payment recorded today by posting an offsetting refund line.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="void-payment-notes">Notes (optional)</Label>
                                    <Input
                                        id="void-payment-notes"
                                        name="notes"
                                        placeholder="Wrong amount or duplicate entry"
                                    />
                                    {errors.notes && (
                                        <p className="text-sm text-destructive-foreground">{errors.notes}</p>
                                    )}
                                </div>
                                {errors.void && <p className="text-sm text-destructive-foreground">{errors.void}</p>}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Void payment
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
