import { Form } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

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

type Props = {
    url: string;
    title: string;
    description: string;
    method?: 'post' | 'delete';
    destructive?: boolean;
    blocked?: boolean;
    children?: ReactNode;
};

export function ConfirmArAction({ url, title, description, method = 'post', destructive, blocked, children }: Props) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" size="sm" />}>{title}</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                    <DialogDescription>{description}</DialogDescription>
                </DialogHeader>
                <Form action={url} method={method} onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            {(children || Object.keys(errors).length > 0) && (
                                <DialogPanel className="flex flex-col gap-2 text-sm">
                                    {children}
                                    {Object.values(errors).map((error) => (
                                        <p key={error} role="alert" className="text-destructive">
                                            {error}
                                        </p>
                                    ))}
                                </DialogPanel>
                            )}
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>
                                    {blocked ? 'Close' : 'Cancel'}
                                </DialogClose>
                                {!blocked && (
                                    <Button
                                        type="submit"
                                        variant={destructive ? 'destructive' : 'default'}
                                        loading={processing}
                                    >
                                        {title}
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
