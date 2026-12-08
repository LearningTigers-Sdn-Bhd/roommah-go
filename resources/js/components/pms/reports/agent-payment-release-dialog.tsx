import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';

export function AgentPaymentReleaseDialog({
    action,
    reference,
    stage,
    close,
}: {
    action: string;
    reference: string;
    stage: string;
    close: () => void;
}) {
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Release units for {reference}</DialogTitle>
                    <DialogDescription>
                        Cancel every confirmed unit in this booking. Checked-in units stay in place. The property’s
                        cancellation policy applies.
                    </DialogDescription>
                </DialogHeader>
                <Form action={action} method="post" onSuccess={close}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-2">
                                <label className="grid gap-1.5 text-sm">
                                    Cancellation reason
                                    <Input
                                        name="reason"
                                        defaultValue={`${stage} not paid by the due time`}
                                        maxLength={500}
                                        required
                                    />
                                </label>
                                {(errors.reason || errors.release) && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.reason || errors.release}
                                    </p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button type="button" variant="outline" />}>Back</DialogClose>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Release units
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
