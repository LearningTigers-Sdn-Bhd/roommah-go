import { X } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogBackdrop,
    DialogClose,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogPortal,
    DialogPrimitive,
    DialogTitle,
    DialogTrigger,
    DialogViewport,
} from '@/components/ui/dialog';

export function EditorDialog({
    label,
    title,
    sheet = false,
    children,
}: {
    label: string;
    title?: string;
    sheet?: boolean;
    children: (close: () => void) => ReactNode;
}) {
    const [open, setOpen] = useState(false);
    const content = (
        <>
            <DialogHeader>
                <DialogTitle>{title ?? label}</DialogTitle>
            </DialogHeader>
            <DialogPanel>{open ? children(() => setOpen(false)) : null}</DialogPanel>
        </>
    );
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="outline" />}>{label}</DialogTrigger>
            {sheet ? <EditorSheet>{content}</EditorSheet> : <DialogPopup>{content}</DialogPopup>}
        </Dialog>
    );
}

function EditorSheet({ children }: { children: ReactNode }) {
    return (
        <DialogPortal>
            <DialogBackdrop />
            <DialogViewport className="flex items-stretch justify-end p-0">
                <DialogPrimitive.Popup
                    data-slot="dialog-popup"
                    className="relative flex w-full min-w-0 max-w-xl flex-col border-s bg-popover text-popover-foreground shadow-lg outline-none transition-transform duration-200 motion-safe:data-ending-style:translate-x-full motion-safe:data-starting-style:translate-x-full rtl:motion-safe:data-ending-style:-translate-x-full rtl:motion-safe:data-starting-style:-translate-x-full"
                >
                    {children}
                    <DialogClose
                        aria-label="Close"
                        className="absolute end-2 top-2"
                        render={<Button size="icon" variant="ghost" />}
                    >
                        <X />
                    </DialogClose>
                </DialogPrimitive.Popup>
            </DialogViewport>
        </DialogPortal>
    );
}
