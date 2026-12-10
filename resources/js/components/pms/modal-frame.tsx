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
    DialogViewport,
} from '@/components/ui/dialog';

const tones = {
    primary: 'bg-primary/10 text-primary',
    warning: 'bg-warning/12 text-warning',
    danger: 'bg-destructive/10 text-destructive',
};

export type ModalTone = keyof typeof tones;

// The centred modal chrome the app uses: big icon, title, short description, then whatever the modal needs.
export function ModalFrame({
    open,
    onOpenChange,
    icon: Icon,
    tone = 'primary',
    title,
    description,
    wide,
    children,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    icon: LucideIcon;
    tone?: ModalTone;
    title: string;
    description: string;
    wide?: boolean;
    children?: ReactNode;
}) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPortal>
                <DialogBackdrop />
                <DialogViewport className="grid-rows-[1fr_auto_1fr]">
                    <DialogPrimitive.Popup
                        className={
                            'relative row-start-2 max-h-[calc(100dvh-2rem)] w-full origin-center overflow-y-auto rounded-3xl border bg-popover p-6 text-center text-popover-foreground shadow-2xl transition-[scale,opacity] duration-200 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0 sm:p-8 ' +
                            (wide ? 'max-w-lg' : 'max-w-md')
                        }
                    >
                        <DialogClose
                            aria-label="Close"
                            render={<Button size="icon" variant="ghost" className="absolute end-3 top-3" />}
                        >
                            <X />
                        </DialogClose>
                        <span className={'mx-auto mb-4 grid size-12 place-items-center rounded-full ' + tones[tone]}>
                            <Icon aria-hidden className="size-6" />
                        </span>
                        <DialogTitle className="text-xl font-semibold tracking-tight">{title}</DialogTitle>
                        <DialogDescription className="mx-auto mt-2 max-w-sm text-sm text-muted-foreground">
                            {description}
                        </DialogDescription>
                        {children}
                    </DialogPrimitive.Popup>
                </DialogViewport>
            </DialogPortal>
        </Dialog>
    );
}
