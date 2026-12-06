import { Link } from '@inertiajs/react';
import { Menu } from 'lucide-react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Dialog, DialogHeader, DialogPanel, DialogPopup, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import type { NavItem } from '@/types/pms';

const areas = ['Today', 'Calendar', 'Units', 'Guests', 'Finance', 'Overview', 'Reports', 'Settings'];

function matches(href: string, current: string) {
    const [path, query] = href.split('?');
    const [currentPath, currentQuery] = current.split('?');
    if (query) {
        const params = new URLSearchParams(currentQuery);
        const requested = new URLSearchParams(query);
        const expectedTab = requested.get('tab');
        return currentPath === path && (params.get('tab') ?? 'arrivals') === expectedTab;
    }
    return currentPath === path || currentPath.startsWith(path + '/');
}

function NavSections({ items, current, onNavigate }: { items: NavItem[]; current: string; onNavigate?: () => void }) {
    const groups = [
        ...areas.filter((area) => items.some((item) => item.area === area)),
        ...new Set(items.filter((item) => !item.area || !areas.includes(item.area)).map((item) => item.area ?? '')),
    ];
    const currentItem = items
        .filter((item) => matches(item.href, current))
        .sort((a, b) => b.href.length - a.href.length)[0];
    return (
        <nav aria-label="Staff navigation" className="flex min-h-full flex-col gap-4">
            {groups.map((area) => {
                const links = items.filter((item) => (item.area ?? '') === area);
                const heading = links.length === 1 && links[0].label === area ? '' : area;
                return (
                    <div
                        key={area}
                        className={
                            area === 'Settings' ? 'mt-auto flex flex-col gap-1 border-t pt-3' : 'flex flex-col gap-1'
                        }
                    >
                        {heading && <h2 className="px-2.5 text-xs font-semibold text-muted-foreground">{heading}</h2>}
                        {links.map((item) => {
                            const active = item === currentItem;
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    aria-current={active ? 'page' : undefined}
                                    onClick={onNavigate}
                                    className={buttonVariants({
                                        size: 'sm',
                                        variant: active ? 'secondary' : 'ghost',
                                        className: 'justify-start',
                                    })}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </div>
                );
            })}
        </nav>
    );
}

export function StaffSidebar({ items, current }: { items: NavItem[]; current: string }) {
    return (
        <aside className="sticky top-0 hidden h-screen w-56 shrink-0 overflow-y-auto border-r bg-card p-4 md:block">
            <NavSections items={items} current={current} />
        </aside>
    );
}

export function StaffMenu({ items, current }: { items: NavItem[]; current: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger
                render={
                    <Button size="icon" variant="outline" className="shrink-0 md:hidden" aria-label="Open navigation" />
                }
            >
                <Menu className="size-4" aria-hidden="true" />
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Navigation</DialogTitle>
                </DialogHeader>
                <DialogPanel>
                    <NavSections items={items} current={current} onNavigate={() => setOpen(false)} />
                </DialogPanel>
            </DialogPopup>
        </Dialog>
    );
}
