import { Form, Link } from '@inertiajs/react';
import { ChevronRight, House, LogOut, Menu, PanelLeft } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { AdminSearch } from '@/components/pms/admin/admin-search';
import { DisplayModeButton } from '@/components/pms/display-mode-button';
import { Toaster } from '@/components/pms/toaster';
import { SupportSessionBanner } from '@/components/pms/support-session-banner';
import { Button } from '@/components/ui/button';
import { Dialog, DialogHeader, DialogPanel, DialogPopup, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { AdminNavigation, currentSection, labelClass, type Navigation } from '@/components/pms/admin/admin-navigation';

function SignOut({ collapsed }: { collapsed?: boolean }) {
    return (
        <Form action="/logout" method="post">
            {({ processing }) => (
                <Button
                    type="submit"
                    variant="ghost"
                    loading={processing}
                    title={collapsed ? 'Sign out' : undefined}
                    className="w-full justify-start gap-3 overflow-hidden px-2.5 sm:h-10"
                >
                    <LogOut className="size-5 shrink-0" />
                    <span className={labelClass(collapsed)}>Sign out</span>
                </Button>
            )}
        </Form>
    );
}

export function AdminLayout({
    title,
    description,
    actions,
    titleLeading,
    titleTrailing,
    children,
    ...navigation
}: Navigation & {
    title: string;
    description?: string;
    titleLeading?: ReactNode;
    titleTrailing?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
}) {
    const [open, setOpen] = useState(false);
    // shortcut: remembered per browser in localStorage, like the display mode.
    const [collapsed, setCollapsed] = useState(
        () => typeof localStorage !== 'undefined' && localStorage.getItem('admin-sidebar') === 'collapsed',
    );
    function toggleSidebar() {
        localStorage.setItem('admin-sidebar', collapsed ? 'open' : 'collapsed');
        setCollapsed(!collapsed);
    }
    const section = currentSection(navigation.items, navigation.current);
    const parent =
        section && section.href !== '/admin' && section.href !== navigation.current.split('?')[0] ? section : undefined;
    const pageLabel = navigation.current.split('?')[0] === section?.href ? section.label : title;
    return (
        <div className="min-h-dvh bg-[color-mix(in_oklab,var(--primary)_7%,var(--background))] text-foreground">
            <Toaster />
            <SupportSessionBanner />
            <a href="#admin-content" className="sr-only focus:not-sr-only focus:bg-card">
                Skip to content
            </a>
            <div className="flex min-h-dvh flex-col md:flex-row">
                <aside
                    className={
                        'sticky top-0 hidden h-dvh shrink-0 flex-col gap-3 overflow-x-hidden px-3 py-4 transition-[width] duration-200 ease-out motion-reduce:transition-none md:flex ' +
                        (collapsed ? 'w-16' : 'w-56')
                    }
                >
                    <Link
                        href="/admin"
                        aria-label="Roommah platform admin"
                        className="flex items-center gap-2.5 pb-2 pl-1"
                    >
                        <img src="/apple-touch-icon.png" alt="" className="size-8 shrink-0 rounded-lg" />
                        <span className={'grid ' + labelClass(collapsed)}>
                            <strong className="text-lg tracking-tight">Roommah</strong>
                            <span className="text-xs text-muted-foreground">Platform admin</span>
                        </span>
                    </Link>
                    <div className="-m-1 min-h-0 flex-1 overflow-y-auto p-1">
                        <AdminNavigation {...navigation} collapsed={collapsed} />
                    </div>
                    <div className="border-t pt-2">
                        <SignOut collapsed={collapsed} />
                    </div>
                </aside>
                <div className="min-w-0 flex-1 bg-background md:m-3 md:ml-0 md:overflow-hidden md:rounded-2xl md:border md:shadow-xs">
                    <header className="flex min-h-14 items-center gap-2 border-b bg-card px-3 sm:gap-4 sm:px-5">
                        <Dialog open={open} onOpenChange={setOpen}>
                            <DialogTrigger
                                render={
                                    <Button
                                        variant="outline"
                                        size="icon"
                                        className="sm:size-10 md:hidden"
                                        aria-label="Open platform navigation"
                                    />
                                }
                            >
                                <Menu />
                            </DialogTrigger>
                            <DialogPopup>
                                <DialogHeader>
                                    <DialogTitle>Platform navigation</DialogTitle>
                                </DialogHeader>
                                <DialogPanel>
                                    <AdminNavigation {...navigation} close={() => setOpen(false)} />
                                    <div className="mt-4 border-t pt-2">
                                        <SignOut />
                                    </div>
                                </DialogPanel>
                            </DialogPopup>
                        </Dialog>
                        <Button
                            variant="ghost"
                            size="icon"
                            className="hidden md:inline-flex sm:size-10"
                            aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                            aria-pressed={collapsed}
                            onClick={toggleSidebar}
                        >
                            <PanelLeft />
                        </Button>
                        <span aria-hidden className="hidden h-5 w-px bg-border md:block" />
                        <nav aria-label="Breadcrumb" className="min-w-0 flex-1">
                            <ol className="flex items-center gap-1 text-sm text-muted-foreground">
                                <li className="shrink-0">
                                    <Link
                                        href="/admin"
                                        className="flex items-center gap-1.5 rounded-md px-1.5 py-1 hover:bg-muted hover:text-foreground"
                                    >
                                        <House aria-hidden className="size-4" />
                                        <span className="hidden sm:inline">Admin</span>
                                    </Link>
                                </li>
                                {parent && (
                                    <li className="flex shrink-0 items-center gap-1">
                                        <ChevronRight aria-hidden className="size-3.5" />
                                        <Link
                                            className="rounded-md px-1.5 py-1 hover:bg-muted hover:text-foreground"
                                            href={parent.href}
                                        >
                                            {parent.label}
                                        </Link>
                                    </li>
                                )}
                                <li className="flex min-w-0 items-center gap-1">
                                    <ChevronRight aria-hidden className="size-3.5 shrink-0" />
                                    <span
                                        aria-current="page"
                                        title={pageLabel}
                                        className="truncate rounded-md bg-muted px-2 py-1 font-medium text-foreground"
                                    >
                                        {pageLabel}
                                    </span>
                                </li>
                            </ol>
                        </nav>
                        <AdminSearch items={navigation.items} />
                        <div className="shrink-0 border-l pl-1 sm:pl-3">
                            <DisplayModeButton />
                        </div>
                    </header>
                    <main id="admin-content" tabIndex={-1} className="flex min-w-0 flex-col gap-4 p-3 sm:p-5">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <div className="flex min-w-0 items-start gap-3">
                                {titleLeading}
                                <div className="grid min-w-0 gap-1">
                                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                                        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                                        {titleTrailing}
                                    </div>
                                    {description && <p className="text-sm text-muted-foreground">{description}</p>}
                                </div>
                            </div>
                            {actions}
                        </div>
                        {children}
                    </main>
                </div>
            </div>
        </div>
    );
}
