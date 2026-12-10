import { Form } from '@inertiajs/react';
import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { ModalFrame, type ModalTone } from '@/components/pms/modal-frame';
import { Button } from '@/components/ui/button';
import { DialogClose } from '@/components/ui/dialog';

// The app's confirmation dialog: centred, big icon, short message, optional detail, then Cancel and the confirming action.
// Use it for any action that is hard to undo. It submits an Inertia form, so it needs no handler code on the page.
export function ConfirmDialog({
    open,
    onOpenChange,
    icon,
    tone = 'warning',
    title,
    description,
    action,
    method,
    data,
    confirmLabel,
    destructive,
    onSuccess,
    children,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    icon: LucideIcon;
    tone?: ModalTone;
    title: string;
    description: string;
    action: string;
    method: 'post' | 'put' | 'delete';
    data?: Record<string, string>;
    confirmLabel: string;
    destructive?: boolean;
    onSuccess?: () => void;
    children?: ReactNode;
}) {
    return (
        <ModalFrame
            open={open}
            onOpenChange={onOpenChange}
            icon={icon}
            tone={tone}
            title={title}
            description={description}
        >
            {children && <div className="mt-5">{children}</div>}
            <Form
                action={action}
                method={method}
                transform={() => data ?? {}}
                options={{ preserveScroll: true }}
                onSuccess={onSuccess}
                className="mt-6 grid grid-cols-2 gap-3"
            >
                {({ processing }) => (
                    <>
                        <DialogClose render={<Button variant="outline" size="lg" type="button" />}>Cancel</DialogClose>
                        <Button
                            type="submit"
                            size="lg"
                            variant={destructive ? 'destructive' : 'default'}
                            loading={processing}
                        >
                            {confirmLabel}
                        </Button>
                    </>
                )}
            </Form>
        </ModalFrame>
    );
}
