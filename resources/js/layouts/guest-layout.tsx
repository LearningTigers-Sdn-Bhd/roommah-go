import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export function GuestLayout({
    propertyName,
    subtitle = 'Online pre-check-in',
    children,
}: {
    propertyName?: string;
    subtitle?: string;
    children: ReactNode;
}) {
    const page = usePage();
    const flashToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="border-b bg-card text-card-foreground">
                <div className="mx-auto flex max-w-2xl items-center justify-between px-5 py-4">
                    <span className="font-semibold tracking-tight">{propertyName || 'Guest portal'}</span>
                    <span className="text-xs text-muted-foreground">{subtitle}</span>
                </div>
            </header>
            <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-5 px-5 py-6">
                {flashToast && (
                    <div
                        role="status"
                        className="rounded-lg border border-success/30 bg-success/10 px-4 py-2.5 text-sm text-foreground"
                    >
                        {flashToast}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
