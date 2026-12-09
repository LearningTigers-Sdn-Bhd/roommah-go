import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type GuestChoice = { id: number; name: string; exactMatch: boolean };

export function ContactLink({
    href,
    search,
    choices,
    linked,
}: {
    href: string;
    search: string;
    choices: GuestChoice[];
    linked: boolean;
}) {
    const [open, setOpen] = useState(Boolean(search));
    const title = linked ? 'Unlink guest' : 'Link to guest';
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" />}>{title}</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                    <DialogDescription>
                        {linked
                            ? 'The chats stay. Only the link to the guest is removed.'
                            : 'Choose the guest profile for this contact.'}
                    </DialogDescription>
                </DialogHeader>
                {linked ? (
                    <DialogFooter>
                        <Form action={href + '/link'} method="delete" onSuccess={() => setOpen(false)}>
                            {({ processing }) => (
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Unlink guest
                                </Button>
                            )}
                        </Form>
                    </DialogFooter>
                ) : (
                    <DialogPanel className="grid gap-3">
                        <Form method="get" action={href} className="grid gap-2">
                            <Label htmlFor="link-guest-search">Guest name</Label>
                            <div className="flex gap-2">
                                <Input id="link-guest-search" name="guest" defaultValue={search} />
                                <Button type="submit" variant="outline">
                                    Search
                                </Button>
                            </div>
                        </Form>
                        {choices.length ? (
                            choices.map((guest) => (
                                <Form
                                    method="post"
                                    action={href + '/link'}
                                    key={guest.id}
                                    onSuccess={() => setOpen(false)}
                                    className="flex flex-wrap items-center justify-between gap-2 border-b py-2"
                                >
                                    {({ processing, errors }) => (
                                        <>
                                            <input type="hidden" name="guest_id" value={guest.id} />
                                            <span>
                                                {guest.name}
                                                {guest.exactMatch && (
                                                    <span className="ms-2 text-sm text-muted-foreground">
                                                        Phone match
                                                    </span>
                                                )}
                                            </span>
                                            <Button
                                                type="submit"
                                                size="sm"
                                                loading={processing}
                                                aria-label={`Link ${guest.name}`}
                                            >
                                                Link
                                            </Button>
                                            {errors.guest_id && (
                                                <p role="alert" className="w-full text-sm">
                                                    {errors.guest_id}
                                                </p>
                                            )}
                                        </>
                                    )}
                                </Form>
                            ))
                        ) : (
                            <p className="text-sm text-muted-foreground">No current guests found.</p>
                        )}
                    </DialogPanel>
                )}
            </DialogPopup>
        </Dialog>
    );
}
