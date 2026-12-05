import { Form, Link, usePage } from '@inertiajs/react';
import { Building2, LogOut } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import type { AuthShared } from '@/types/pms';

type PageProps = {
    auth?: AuthShared;
    name?: string;
    status?: string | null;
};

export function AppLayout({ title, actions, children }: { title: string; actions?: ReactNode; children: ReactNode }) {
    const page = usePage<PageProps>();
    const auth = page.props.auth;
    const flashToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const prop = auth?.property ?? null;
    const navItems = auth?.nav ?? [];
    const currentPath = page.url.split('?')[0];

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="border-b bg-card text-card-foreground">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-6 py-3">
                    <div className="flex min-w-0 items-center gap-4">
                        <Link
                            href={prop ? `/p/${prop.code}` : '/'}
                            className="flex shrink-0 items-center gap-2 font-semibold tracking-tight"
                        >
                            <Building2 className="size-4 text-primary" aria-hidden="true" />
                            <span>{prop ? prop.name : 'Roommah'}</span>
                            {prop && (
                                <span className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                                    {prop.code}
                                </span>
                            )}
                        </Link>
                        {navItems.length > 0 && (
                            <nav
                                aria-label={prop ? 'Property navigation' : 'Platform navigation'}
                                className="flex items-center gap-1 overflow-x-auto"
                            >
                                {navItems.map((item) => {
                                    const active = currentPath === item.href || currentPath.startsWith(item.href + '/');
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
                    <div className="flex shrink-0 items-center gap-3 text-sm">
                        {prop && (
                            <span className="hidden text-muted-foreground tabular-nums lg:inline">
                                Business date: {prop.businessDate}
                            </span>
                        )}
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
