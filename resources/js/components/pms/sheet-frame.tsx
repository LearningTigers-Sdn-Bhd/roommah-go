import { X, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogBackdrop,
    DialogClose,
    DialogDescription,
    DialogPortal,
    DialogPrimitive,
    DialogTitle,
} from '@/components/ui/dialog';

// A panel that slides in from the right for forms with room to breathe. Put a Form around SheetBody and SheetFooter.
export function SheetFrame({
    open,
    onOpenChange,
    icon: Icon,
    title,
    description,
    children,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    icon: LucideIcon;
    title: string;
    description: string;
    children: ReactNode;
}) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPortal>
                <DialogBackdrop />
                <DialogPrimitive.Popup className="fixed inset-y-0 right-0 z-50 flex w-[min(34rem,100vw)] flex-col border-l bg-popover text-popover-foreground shadow-2xl outline-none transition-transform duration-300 ease-out sm:inset-y-2 sm:right-2 sm:rounded-3xl sm:border data-ending-style:translate-x-full data-starting-style:translate-x-full">
                    <header className="flex items-start gap-4 border-b px-6 py-5">
                        <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-primary/10 text-primary">
                            <Icon aria-hidden className="size-5.5" />
                        </span>
                        <div className="grid min-w-0 flex-1 gap-1">
                            <DialogTitle className="text-lg leading-tight font-semibold tracking-tight">
                                {title}
                            </DialogTitle>
                            <DialogDescription className="text-sm text-muted-foreground">
                                {description}
                            </DialogDescription>
                        </div>
                        <DialogClose
                            aria-label="Close"
                            render={<Button size="icon" variant="ghost" className="-mt-1 -me-2 shrink-0" />}
                        >
                            <X />
                        </DialogClose>
                    </header>
                    {children}
                </DialogPrimitive.Popup>
            </DialogPortal>
        </Dialog>
    );
}

export function SheetBody({ children }: { children: ReactNode }) {
    return (
        <div className="grid min-h-0 flex-1 content-start gap-6 overflow-y-auto overscroll-contain px-6 py-6">
            {children}
        </div>
    );
}

export function SheetFooter({ children }: { children: ReactNode }) {
    return (
        <footer className="flex items-center justify-end gap-3 rounded-b-3xl border-t bg-muted/30 px-6 py-4">
            {children}
        </footer>
    );
}

// A titled group of fields inside a sheet.
export function SheetSection({ title, note, children }: { title: string; note?: string; children: ReactNode }) {
    return (
        <section aria-label={title} className="grid gap-4">
            <div>
                <h3 className="text-xs font-semibold tracking-wider text-muted-foreground uppercase">{title}</h3>
                {note && <p className="mt-1 text-sm text-muted-foreground">{note}</p>}
            </div>
            {children}
        </section>
    );
}
