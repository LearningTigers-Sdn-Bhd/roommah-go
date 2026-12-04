import { Form } from '@inertiajs/react';
import { Trash2 } from 'lucide-react';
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

export function VoidFolioDialog({ actionUrl }: Props) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" />}>
                <Trash2 className="size-4" />
                Void folio
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Void folio</DialogTitle>
                    <DialogDescription>
                        Voids this open folio at 0.00 balance (only when no payments were recorded). This cannot be
                        undone.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="void-folio-reason">Reason</Label>
                                    <Input
                                        id="void-folio-reason"
                                        name="reason"
                                        placeholder="Why is this folio being voided?"
                                        required
                                    />
                                    {errors.reason && (
                                        <p className="text-sm text-destructive-foreground">{errors.reason}</p>
                                    )}
                                </div>
                                {errors.folio && <p className="text-sm text-destructive-foreground">{errors.folio}</p>}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Void folio
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
