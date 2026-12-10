import { Link } from '@inertiajs/react';
import { Bot, Info, Percent, Share2, Store, ToggleRight, Users, type LucideIcon } from 'lucide-react';

import type { Shell } from '@/components/pms/admin/property/types';

export type PropertyTab = 'overview' | 'staff' | 'features' | 'ota' | 'channels' | 'chat' | 'commissions';

export const tabLabels: Record<PropertyTab, string> = {
    overview: 'Overview',
    staff: 'Staff',
    features: 'Features',
    ota: 'OTA checklist',
    channels: 'Channels',
    chat: 'Chat and API',
    commissions: 'Commissions',
};

export function PropertyTabs({ shell, tab }: { shell: Shell; tab: PropertyTab }) {
    const base = `/admin/properties/${shell.code}`;
    const items: [PropertyTab, string, LucideIcon, boolean, number?][] = [
        ['overview', base, Info, true],
        ['staff', `${base}/staff`, Users, true, shell.staff_count],
        ['features', `${base}/features`, ToggleRight, true],
        ['ota', `${base}/ota-checklist`, Store, true],
        ['channels', `${base}/channels`, Share2, shell.channels_on],
        ['chat', `${base}/chat-api`, Bot, shell.chat_api_on],
        ['commissions', `${base}/commissions`, Percent, true],
    ];
    return (
        <nav aria-label="Property sections" className="-mb-2 overflow-x-auto border-b">
            <ul className="flex min-w-max gap-1">
                {items
                    .filter(([, , , show]) => show)
                    .map(([id, href, Icon, , count]) => (
                        <li key={id}>
                            <Link
                                href={href}
                                aria-current={tab === id ? 'page' : undefined}
                                className="-mb-px inline-flex items-center gap-2 border-b-2 border-transparent px-3.5 py-3 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-primary"
                            >
                                <Icon aria-hidden className="size-4" />
                                {tabLabels[id]}
                                {count !== undefined && (
                                    <span className="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums">
                                        {count}
                                    </span>
                                )}
                            </Link>
                        </li>
                    ))}
            </ul>
        </nav>
    );
}
