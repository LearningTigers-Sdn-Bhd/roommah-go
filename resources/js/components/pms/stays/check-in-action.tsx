import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { CreditOverrideField } from '@/components/pms/stays/credit-override-field';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';

export function CheckInAction({ url, canOverrideCredit }: { url: string; canOverrideCredit: boolean }) {
    const form = useForm({ status: 'checked_in', credit_override_reason: '' });
    const [open, setOpen] = useState(false);
    const error = form.errors.credit_override_reason;
    const checkIn = () =>
        form.post(url, {
            preserveScroll: true,
            onError: (errors) => {
                if (errors.credit_override_reason && canOverrideCredit) setOpen(true);
            },
        });

    return (
        <div className="grid justify-items-end gap-1">
            <Button type="button" size="sm" loading={form.processing} onClick={checkIn}>
                Check in
            </Button>
            {form.errors.status && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {form.errors.status}
                </p>
            )}
            {!open && <CreditOverrideField error={error} canOverride={false} />}
            <Dialog
                open={open}
                onOpenChange={(next) => {
                    setOpen(next);
                    if (!next) form.reset('credit_override_reason');
                }}
            >
                <DialogPopup>
                    <DialogHeader>
                        <DialogTitle>Override credit limit</DialogTitle>
                        <DialogDescription>Record why this booking can check in.</DialogDescription>
                    </DialogHeader>
                    <CreditOverrideField
                        canOverride={canOverrideCredit}
                        error={error}
                        value={form.data.credit_override_reason}
                        onChange={(reason) => form.setData('credit_override_reason', reason)}
                    />
                    <DialogFooter>
                        <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                        <Button
                            onClick={checkIn}
                            loading={form.processing}
                            disabled={!form.data.credit_override_reason.trim()}
                        >
                            Override and check in
                        </Button>
                    </DialogFooter>
                </DialogPopup>
            </Dialog>
        </div>
    );
}
