import { Link } from '@inertiajs/react';
import {
    Building2,
    CalendarDays,
    ClipboardList,
    Handshake,
    Inbox,
    LayoutDashboard,
    PanelLeft,
    Settings2,
    ShieldCheck,
    Wallet,
    type LucideIcon,
} from 'lucide-react';
import { Tooltip, TooltipPrimitive, TooltipTrigger } from '@/components/ui/tooltip';
import type { NavItem } from '@/types/pms';

const sections = [
    { name: 'Workspace', links: [['/admin', LayoutDashboard]] },
    {
        name: 'Portfolio',
        links: [
            ['/admin/properties', Building2],
            ['/admin/onboarding', ClipboardList],
            ['/admin/partners', Handshake],
        ],
    },
    {
        name: 'Operations',
        links: [
            ['/admin/enquiries', Inbox],
            ['/admin/booking-registry', CalendarDays],
            ['/admin/commissions', Wallet],
        ],
    },
    {
        name: 'Administration',
        links: [
            ['/admin/settings', Settings2],
            ['/admin/sign-in-log', ShieldCheck],
        ],
    },
] satisfies { name: string; links: [string, LucideIcon][] }[];

export const labelClass = (collapsed?: boolean) =>
    'overflow-hidden whitespace-nowrap transition-opacity duration-200 motion-reduce:transition-none ' +
    (collapsed ? 'opacity-0' : '');

function NavTooltip({ label }: { label: string }) {
    return (
        <TooltipPrimitive.Portal>
            <TooltipPrimitive.Positioner side="right" sideOffset={12} className="z-50">
                <TooltipPrimitive.Popup className="rounded-lg bg-foreground px-3 py-1.5 text-sm font-medium text-background shadow-md transition-[opacity,scale] data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0">
                    <TooltipPrimitive.Arrow className="data-[side=right]:-left-[13px] data-[side=right]:-rotate-90">
                        <svg width="20" height="10" viewBox="0 0 20 10" aria-hidden className="fill-foreground">
                            <path d="M9.66 .5 L0 10 H20 L10.34 .5 a.7 .7 0 0 0 -.68 0Z" />
                        </svg>
                    </TooltipPrimitive.Arrow>
                    {label}
                </TooltipPrimitive.Popup>
            </TooltipPrimitive.Positioner>
        </TooltipPrimitive.Portal>
    );
}

export type Navigation = { items: NavItem[]; current: string };

export function currentSection(items: NavItem[], current: string) {
    const path = current.split('?')[0];
    return items
        .filter((item) => path === item.href || path.startsWith(item.href + '/'))
        .sort((a, b) => b.href.length - a.href.length)[0];
}

export function AdminNavigation({
    items,
    current,
    close,
    collapsed,
}: Navigation & { close?: () => void; collapsed?: boolean }) {
    const active = currentSection(items, current);
    const known = new Set(sections.flatMap((section) => section.links.map(([href]) => href)));
    const other = items.filter((item) => !known.has(item.href));
    const groups = [
        ...sections,
        { name: 'More', links: other.map((item): [string, LucideIcon] => [item.href, PanelLeft]) },
    ];
    return (
        <nav aria-label="Platform navigation" className="flex flex-col">
            {groups.map(({ name, links }, index) => {
                const visible = links.flatMap(([href, Icon]) => {
                    const item = items.find((item) => item.href === href);
                    return item ? [{ item, Icon }] : [];
                });
                if (!visible.length) return null;
                return (
                    <div key={name} className={index > 0 ? 'mt-3 border-t pt-3' : undefined}>
                        <h2
                            aria-hidden={collapsed}
                            className={
                                'overflow-hidden px-2.5 text-[11px] font-semibold tracking-wider whitespace-nowrap text-muted-foreground uppercase transition-all duration-200 motion-reduce:transition-none ' +
                                (collapsed ? 'mb-0 h-0 opacity-0' : 'mb-1.5 h-4')
                            }
                        >
                            {name}
                        </h2>
                        <div className="grid grid-cols-[minmax(0,1fr)] gap-0.5">
                            {visible.map(({ item, Icon }) => (
                                <Tooltip key={item.href} disabled={!collapsed}>
                                    <TooltipTrigger
                                        render={
                                            <Link
                                                href={item.href}
                                                onClick={close}
                                                aria-current={item === active ? 'page' : undefined}
                                                className={
                                                    'flex h-10 w-full items-center gap-3 rounded-xl px-2.5 text-sm font-medium transition-colors hover:bg-primary/10 focus-visible:outline-ring motion-reduce:transition-none aria-[current=page]:bg-background aria-[current=page]:font-semibold aria-[current=page]:text-primary aria-[current=page]:shadow-xs aria-[current=page]:ring-1 aria-[current=page]:ring-primary/15 '
                                                }
                                            />
                                        }
                                    >
                                        <Icon aria-hidden className="size-5 shrink-0" />
                                        <span className={labelClass(collapsed)}>{item.label}</span>
                                    </TooltipTrigger>
                                    <NavTooltip label={item.label} />
                                </Tooltip>
                            ))}
                        </div>
                    </div>
                );
            })}
        </nav>
    );
}
