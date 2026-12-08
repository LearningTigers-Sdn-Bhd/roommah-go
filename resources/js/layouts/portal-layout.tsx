import { Form, Head, Link, usePage } from '@inertiajs/react';
import { Building2 } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import type { AuthShared } from '@/types/pms';

type PortalProps = {
    companyPortalProperty?: NonNullable<AuthShared['property']>;
};

export function usePortalProperty() {
    const property = usePage<PortalProps>().props.companyPortalProperty;
    return { property, base: property ? `/portal/${property.code}` : '/portal', currency: property?.currency ?? '' };
}

export function PortalLayout({
    title,
    children,
    actions,
}: {
    title: string;
    children: ReactNode;
    actions?: ReactNode;
}) {
    const page = usePage<PortalProps>();
    const { base, property } = usePortalProperty();
    const path = page.url.split('?')[0];
    const tabs = property
        ? [
              ['', 'Dashboard'],
              ['/bookings', 'Bookings'],
              ['/statements', 'Statements'],
              ['/company', 'Company'],
          ]
        : [
              ['', 'Dashboard'],
              ['/properties', 'Properties'],
          ];
    const flash = typeof page.flash?.toast === 'string' ? page.flash.toast : null;

    return (
        <div className="min-h-screen bg-background text-foreground">
            <Head title={title} />
            <header className="border-b bg-card">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
                    <Link href={base} className="flex items-center gap-2 font-semibold">
                        <Building2 className="size-4 text-primary" aria-hidden="true" />
                        {property?.name ?? 'Company portal'}
                    </Link>
                    <div className="flex items-center gap-2">
                        {property && (
                            <Link
                                href="/portal/properties"
                                className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                            >
                                Switch property
                            </Link>
                        )}
                        <Link href="/account/security" className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                            Account
                        </Link>
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <Button size="sm" variant="outline" type="submit" loading={processing}>
                                    Sign out
                                </Button>
                            )}
                        </Form>
                    </div>
                </div>
                <nav
                    aria-label="Company portal"
                    className="mx-auto flex max-w-6xl gap-1 overflow-x-auto px-4 pb-2 sm:px-6"
                >
                    {tabs.map(([suffix, label]) => {
                        const href = base + suffix;
                        const active = path === href || (suffix !== '' && path.startsWith(href + '/'));
                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active ? 'page' : undefined}
                                className={buttonVariants({ size: 'sm', variant: active ? 'secondary' : 'ghost' })}
                            >
                                {label}
                            </Link>
                        );
                    })}
                </nav>
            </header>
            <main className="mx-auto flex max-w-6xl flex-col gap-6 px-4 py-6 sm:px-6">
                {flash && (
                    <p role="status" className="rounded-lg border bg-card p-3 text-sm">
                        {flash}
                    </p>
                )}
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                    {actions}
                </div>
                {children}
            </main>
        </div>
    );
}
