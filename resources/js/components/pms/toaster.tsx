import { Toast } from '@base-ui/react/toast';
import { router, usePage } from '@inertiajs/react';
import { Check, X } from 'lucide-react';
import { useEffect, useRef } from 'react';

import { Button } from '@/components/ui/button';

const TIMEOUT = 4500;
const manager = Toast.createToastManager();

let last = { title: '', at: 0 };

// Show a short message from anywhere: toast('Saved.')
export const toast = (title: string) => {
    // Inertia can report one flash message more than once for a single response; show it once.
    const now = Date.now();
    if (title === last.title && now - last.at < 600) return;
    last = { title, at: now };
    manager.add({ title });
};

// Closes the toast after TIMEOUT. Only the pointer being on the toast pauses it, not window focus.
function ToastItem({ item }: { item: ReturnType<typeof Toast.useToastManager>['toasts'][number] }) {
    const remaining = useRef(TIMEOUT);
    const startedAt = useRef(0);
    const timer = useRef<number>(undefined);
    const start = () => {
        startedAt.current = Date.now();
        timer.current = window.setTimeout(() => manager.close(item.id), remaining.current);
    };
    const pause = () => {
        window.clearTimeout(timer.current);
        remaining.current -= Date.now() - startedAt.current;
    };
    useEffect(() => {
        start();
        return () => window.clearTimeout(timer.current);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- runs once per toast
    }, []);
    return (
        <Toast.Root
            toast={item}
            onMouseEnter={pause}
            onMouseLeave={start}
            className="group relative flex w-full items-center gap-3 overflow-hidden rounded-2xl border bg-popover/90 py-3 pr-3 pl-3 text-popover-foreground shadow-xl backdrop-blur-md transition-[opacity,translate,scale] duration-300 ease-out data-ending-style:-translate-y-3 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:-translate-y-3 data-starting-style:scale-95 data-starting-style:opacity-0"
        >
            <span className="grid size-8 shrink-0 place-items-center rounded-full bg-success/15 text-success">
                <Check aria-hidden className="size-4 stroke-[3]" />
            </span>
            <Toast.Content className="min-w-0 flex-1">
                <Toast.Title className="text-sm leading-snug font-medium" />
                <Toast.Description className="text-xs text-muted-foreground" />
            </Toast.Content>
            <Toast.Close
                aria-label="Dismiss"
                render={
                    <Button
                        size="icon-xs"
                        variant="ghost"
                        className="shrink-0 opacity-60 transition-opacity group-hover:opacity-100"
                    />
                }
            >
                <X />
            </Toast.Close>
        </Toast.Root>
    );
}

function ToastList() {
    const { toasts } = Toast.useToastManager();
    return toasts.map((item) => <ToastItem key={item.id} item={item} />);
}

// Mount once per layout. The server's flash message appears here instead of in the page.
export function Toaster() {
    const first = usePage().flash?.toast;
    useEffect(() => {
        // The flash event fires on every response, so the same message twice in a row still shows twice.
        const stop = router.on('flash', (event) => {
            const message = event.detail.flash?.toast;
            if (typeof message === 'string') toast(message);
        });
        if (typeof first === 'string') toast(first);
        return stop;
        // eslint-disable-next-line react-hooks/exhaustive-deps -- only the message on first load matters
    }, []);
    return (
        <Toast.Provider toastManager={manager} timeout={0} limit={3}>
            <Toast.Portal>
                <Toast.Viewport className="fixed top-4 left-1/2 z-[70] flex w-[min(24rem,calc(100vw-2rem))] -translate-x-1/2 flex-col gap-2 outline-none">
                    <ToastList />
                </Toast.Viewport>
            </Toast.Portal>
        </Toast.Provider>
    );
}
