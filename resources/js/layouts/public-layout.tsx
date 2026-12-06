import { Link } from '@inertiajs/react';
import { House } from 'lucide-react';
import type { ReactNode } from 'react';

import { buttonVariants } from '@/components/ui/button';

export function PublicLayout({ children }: { children: ReactNode }) {
    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="border-b border-border">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-5 py-4 sm:px-8">
                    <Link href="/" className="flex items-center gap-2 font-semibold tracking-tight">
                        <House className="size-5 text-primary" aria-hidden="true" /> Roommah
                    </Link>
                    <nav
                        aria-label="Main navigation"
                        className="flex flex-wrap items-center gap-4 text-sm font-medium sm:gap-6"
                    >
                        <Link href="/features">Features</Link>
                        <Link href="/pricing">Pricing</Link>
                        <Link href="/contact">Contact</Link>
                        <Link href="/login" className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            Sign in
                        </Link>
                    </nav>
                </div>
            </header>
            <main className="mx-auto flex w-full max-w-7xl flex-1 flex-col gap-12 px-5 py-12 sm:px-8 sm:py-16">
                {children}
            </main>
            <footer className="border-t border-border">
                <div className="mx-auto flex max-w-7xl flex-wrap justify-between gap-4 px-5 py-6 text-sm text-muted-foreground sm:px-8">
                    <span>Roommah · Short-term rental management</span>
                    <Link href="/contact" className="underline">
                        Contact Roommah
                    </Link>
                </div>
            </footer>
        </div>
    );
}
