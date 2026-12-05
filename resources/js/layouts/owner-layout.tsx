import { Form, Link, usePage } from '@inertiajs/react';
import { Building2, KeyRound, LogOut, ShieldCheck } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import type { AuthShared, OwnerPortalShared } from '@/types/pms';

type PageProps = {
    auth?: AuthShared;
    ownerPortal?: OwnerPortalShared;
};

export function OwnerLayout({ title, actions, children }: { title: string; actions?: ReactNode; children: ReactNode }) {
    const page = usePage<PageProps>();
    const auth = page.props.auth;
    const portal = page.props.ownerPortal;
    const prop = portal?.property ?? null;
    const navItems = portal?.nav ?? [];
    const properties = portal?.properties ?? [];
    const flashToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const currentPath = page.url.split('?')[0];

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="border-b bg-card text-card-foreground">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-6 py-3">
                    <div className="flex min-w-0 items-center gap-4">
                        <Link
                            href={prop ? `/owner/${prop.code}` : '/owner'}
                            className="flex shrink-0 items-center gap-2 font-semibold tracking-tight"
                        >
                            <Building2 className="size-4 text-primary" aria-hidden="true" />
                            <span>{prop ? prop.name : 'Owner portal'}</span>
                        </Link>
                        {prop && navItems.length > 0 && (
                            <nav
                                aria-label="Owner portal navigation"
                                className="flex items-center gap-1 overflow-x-auto"
                            >
                                {navItems.map((item) => {
                                    const active =
                                        currentPath === item.href ||
                                        (item.href !== `/owner/${prop.code}` &&
                                            currentPath.startsWith(item.href + '/'));
                                    return (
                                        <Link
                                            key={item.href}
                                            href={item.href}
                                            aria-current={active ? 'page' : undefined}
                                            className={buttonVariants({
                                                size: 'sm',
                                                variant: active ? 'secondary' : 'ghost',
                                            })}
                                        >
                                            {item.label}
                                        </Link>
                                    );
                                })}
                            </nav>
                        )}
                    </div>
                    <div className="flex shrink-0 items-center gap-2 text-sm">
                        {properties.length > 1 && (
                            <Link href="/owner" className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                                Switch property
                            </Link>
                        )}
                        <Link
                            href="/account/security"
                            aria-label="Account security"
                            className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                        >
                            <ShieldCheck className="size-3.5" aria-hidden="true" />
                            <span className="hidden sm:inline">Security</span>
                        </Link>
                        <Link
                            href="/account/password"
                            aria-label="Change password"
                            className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                        >
                            <KeyRound className="size-3.5" aria-hidden="true" />
                            <span className="hidden sm:inline">Password</span>
                        </Link>
                        {auth?.user && (
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="outline" size="sm" loading={processing}>
                                        <LogOut className="size-3.5" aria-hidden="true" />
                                        Sign out
                                    </Button>
                                )}
                            </Form>
                        )}
                    </div>
                </div>
            </header>
            <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 px-6 py-6">
                {flashToast && (
                    <div
                        role="status"
                        className="rounded-lg border border-success/30 bg-success/10 px-4 py-2.5 text-sm text-foreground"
                    >
                        {flashToast}
                    </div>
                )}
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                    {actions && <div className="flex items-center gap-2">{actions}</div>}
                </div>
                {children}
            </main>
        </div>
    );
}
