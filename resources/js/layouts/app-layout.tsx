import { Form, Link, usePage } from '@inertiajs/react';
import { Building2, ChevronsUpDown, LogOut } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { AssistantChat } from '@/components/pms/ai-assistant/assistant-chat';
import { SupportSessionBanner } from '@/components/pms/support-session-banner';

import { Button, buttonVariants } from '@/components/ui/button';
import { Dialog, DialogHeader, DialogPanel, DialogPopup, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { AdminLayout } from '@/layouts/admin-layout';
import { StaffMenu, StaffSidebar } from '@/layouts/staff-sidebar';
import type { AuthShared, NavItem } from '@/types/pms';

type PageProps = {
    auth?: AuthShared;
    staffChatUrl?: string;
    name?: string;
    status?: string | null;
};

type GroupScope = { name: string; href: string; navigation: NavItem[]; properties: NavItem[] };

export function AppLayout({
    title,
    description,
    actions,
    children,
    group,
}: {
    title: string;
    description?: string;
    actions?: ReactNode;
    children: ReactNode;
    group?: GroupScope;
}) {
    const page = usePage<PageProps>();
    const auth = page.props.auth;
    const property = auth?.property;
    const flashToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const staff = Boolean(property || group);
    const items = group?.navigation ?? auth?.nav ?? [];
    const from = group?.href ?? (property ? `/p/${property.code}` : '/');
    const name = group?.name ?? property?.name ?? 'Roommah';
    const switcher = group?.properties ?? auth?.switcher ?? [];

    if (!staff && items.some((item) => item.href === '/admin')) {
        return (
            <AdminLayout
                title={title}
                description={description}
                actions={actions}
                items={items}
                current={page.url}
                flash={flashToast}
            >
                {children}
            </AdminLayout>
        );
    }

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <SupportSessionBanner />
            <header className="border-b bg-card text-card-foreground">
                <div className="flex min-w-0 items-center justify-between gap-2 px-3 py-3 sm:gap-4 sm:px-6">
                    <div className="flex min-w-0 items-center gap-2 sm:gap-4">
                        {staff && items.length > 0 && <StaffMenu items={items} current={page.url} />}
                        <PropertySwitcher
                            from={from}
                            name={name}
                            detail={group ? 'All properties' : property?.code}
                            links={switcher}
                        />
                        {!staff && items.length > 0 && <PlatformLinks items={items} current={page.url.split('?')[0]} />}
                    </div>
                    <div className="flex shrink-0 items-center gap-3 text-sm">
                        {property && (
                            <span className="hidden text-muted-foreground tabular-nums lg:inline">
                                Business date {property.businessDate}
                            </span>
                        )}
                        {page.props.staffChatUrl && auth?.user && (
                            <AssistantChat
                                key={page.props.staffChatUrl}
                                url={page.props.staffChatUrl}
                                label="Ask Roommah"
                                identity={String(auth.user.id)}
                            />
                        )}
                        {auth?.user && (
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <Button
                                        type="submit"
                                        variant="outline"
                                        size="sm"
                                        loading={processing}
                                        aria-label="Sign out"
                                    >
                                        <LogOut className="size-3.5" aria-hidden="true" />
                                        <span className="hidden sm:inline">Sign out</span>
                                    </Button>
                                )}
                            </Form>
                        )}
                    </div>
                </div>
            </header>
            <div className="flex flex-1">
                {staff && items.length > 0 && <StaffSidebar items={items} current={page.url} />}
                <main className="mx-auto flex w-full min-w-0 max-w-7xl flex-1 flex-col gap-5 px-3 py-5 sm:px-6 sm:py-6">
                    {flashToast && (
                        <div
                            role="status"
                            className="rounded-lg border border-success/30 bg-success/10 px-4 py-2.5 text-sm text-foreground"
                        >
                            {flashToast}
                        </div>
                    )}
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
                    </div>
                    {children}
                </main>
            </div>
        </div>
    );
}

function PropertySwitcher({
    from,
    name,
    detail,
    links,
}: {
    from: string;
    name: string;
    detail?: string;
    links: NavItem[];
}) {
    const [open, setOpen] = useState(false);
    const identity = (
        <>
            <Building2 className="size-4 shrink-0 text-primary" aria-hidden="true" />
            <span className="truncate">{name}</span>
            {detail && (
                <span className="hidden shrink-0 font-mono text-xs text-muted-foreground sm:inline">{detail}</span>
            )}
        </>
    );
    if (links.length <= 1) {
        return (
            <Link href={from} className="flex min-w-0 items-center gap-2 text-sm font-semibold">
                {identity}
            </Link>
        );
    }
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger
                render={
                    <Button
                        variant="ghost"
                        size="sm"
                        className="min-w-0 justify-start px-1"
                        aria-label={`Switch property. Current view ${name}`}
                    />
                }
            >
                {identity}
                <ChevronsUpDown className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Switch property</DialogTitle>
                </DialogHeader>
                <DialogPanel className="flex flex-col gap-1">
                    {links.map((link) => (
                        <Link
                            key={link.href}
                            href={link.href}
                            onClick={() => setOpen(false)}
                            className={buttonVariants({
                                size: 'sm',
                                variant: link.href === from ? 'secondary' : 'ghost',
                                className: 'justify-start',
                            })}
                        >
                            <span className="truncate">{link.label}</span>
                            {link.detail && (
                                <span className="truncate text-xs text-muted-foreground">{link.detail}</span>
                            )}
                        </Link>
                    ))}
                </DialogPanel>
            </DialogPopup>
        </Dialog>
    );
}

function PlatformLinks({ items, current }: { items: NavItem[]; current: string }) {
    return (
        <nav aria-label="Platform navigation" className="flex items-center gap-1 overflow-x-auto">
            {items.map((item) => {
                const active = current === item.href || current.startsWith(item.href + '/');
                return (
                    <Link
                        key={item.href}
                        href={item.href}
                        aria-current={active ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: active ? 'secondary' : 'ghost' })}
                    >
                        {item.label}
                    </Link>
                );
            })}
        </nav>
    );
}
