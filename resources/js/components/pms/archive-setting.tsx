import { Form } from '@inertiajs/react';
import { useState } from 'react';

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
    DialogTrigger,
} from '@/components/ui/dialog';

export function ArchiveSetting({ url, name }: { url: string; name: string }) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="outline" />}>Archive</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Archive {name}?</DialogTitle>
                    <DialogDescription>
                        Existing records will keep their history. This item will leave settings and new pickers.
                    </DialogDescription>
                </DialogHeader>
                <Form action={url} method="delete" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            {(errors.archive || errors.facility) && (
                                <DialogPanel>
                                    <p role="alert" className="text-sm text-destructive">
                                        {errors.archive || errors.facility}
                                    </p>
                                </DialogPanel>
                            )}
                            <DialogFooter>
                                <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Archive
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
