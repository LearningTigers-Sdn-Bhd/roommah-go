import { Form } from '@inertiajs/react';
import { CreditCard } from 'lucide-react';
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
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';

type Props = {
    actionUrl: string;
    currency: string;
    projectedTotal: string;
    enabled: boolean;
};

export function PayOnlineDialog({ actionUrl, currency, projectedTotal, enabled }: Props) {
    const [open, setOpen] = useState(false);

    if (!enabled) {
        return (
            <TooltipProvider>
                <Tooltip>
                    <TooltipTrigger
                        render={<Button type="button" variant="outline" disabled aria-label="Pay online (disabled)" />}
                    >
                        <CreditCard className="size-4" />
                        Pay online
                    </TooltipTrigger>
                    <TooltipContent>Online payments are off: Curlec keys are not set.</TooltipContent>
                </Tooltip>
            </TooltipProvider>
        );
    }

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" />}>
                <CreditCard className="size-4" />
                Pay online
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Create Curlec payment order</DialogTitle>
                    <DialogDescription>
                        The server calculates the exact amount due ({currency} {projectedTotal}) and creates an online
                        Curlec order.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-3">
                                <p className="text-sm tabular-nums text-muted-foreground">
                                    Amount due:{' '}
                                    <span className="font-medium text-foreground">
                                        {currency} {projectedTotal}
                                    </span>
                                </p>
                                {errors.curlec && (
                                    <p className="text-sm text-destructive-foreground">{errors.curlec}</p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={processing}>
                                    Create Curlec order
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
