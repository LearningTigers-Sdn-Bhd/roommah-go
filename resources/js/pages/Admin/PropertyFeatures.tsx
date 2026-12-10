import {
    BedDouble,
    Boxes,
    Bus,
    Calculator,
    CalendarCheck,
    FileText,
    Globe,
    KeyRound,
    MonitorSmartphone,
    Share2,
    Ship,
    ToggleRight,
    Sparkles,
    type LucideIcon,
} from 'lucide-react';
import { useState } from 'react';

import {
    AiChildren,
    BookingModeChild,
    DoorLockChildren,
    type AiAssistantAdmin,
} from '@/components/pms/admin/property/feature-children';
import { FeatureRow, type Feature } from '@/components/pms/admin/property/feature-row';
import { EmptyState } from '@/components/pms/empty-state';
import { PropertyShell } from '@/components/pms/admin/property/shell';
import type { Shell } from '@/components/pms/admin/property/types';

type Props = {
    shell: Shell;
    code: string;
    name: string;
    features: Feature[];
    channelsActive: boolean;
    aiAssistant?: AiAssistantAdmin | null;
    doorLocks?: { ttlock: boolean; elock: boolean } | null;
    bookingMode?: 'microsite' | 'api' | '';
};

const icons: Record<string, LucideIcon> = {
    'channel-manager': Share2,
    'door-locks': KeyRound,
    'booking-engine': Globe,
    'e-invoicing': FileText,
    'accounting-integration': Calculator,
    'bed-room-types': BedDouble,
    'ai-assistant': Sparkles,
    kiosks: MonitorSmartphone,
    boats: Ship,
    'land-transfers': Bus,
    facilities: CalendarCheck,
};

const filters = [
    { id: 'all', label: 'All' },
    { id: 'on', label: 'On' },
    { id: 'off', label: 'Off' },
] as const;

const sections = [
    {
        title: 'Sales and channels',
        note: 'How guests find and book the property',
        names: ['booking-engine', 'channel-manager'],
    },
    {
        title: 'Guest experience',
        note: 'What guests use during their stay',
        names: ['ai-assistant', 'door-locks', 'kiosks'],
    },
    {
        title: 'Operations',
        note: 'Running the property day to day',
        names: ['bed-room-types', 'facilities', 'boats', 'land-transfers'],
    },
    {
        title: 'Finance and compliance',
        note: 'Reporting and accounting',
        names: ['e-invoicing', 'accounting-integration'],
    },
];

export default function PropertyFeatures({ shell, code, features, aiAssistant, doorLocks, bookingMode }: Props) {
    const [filter, setFilter] = useState<(typeof filters)[number]['id']>('all');
    const countOf = (id: string) =>
        id === 'all' ? features.length : features.filter((item) => (id === 'on') === item.active).length;
    const shown = features.filter((item) => filter === 'all' || (filter === 'on') === item.active);
    const known = new Set(sections.flatMap((section) => section.names));
    const groups = [
        ...sections.map((section) => ({
            ...section,
            items: section.names.flatMap((name) => shown.filter((item) => item.name === name)),
        })),
        { title: 'Other', note: 'More modules', names: [], items: shown.filter((item) => !known.has(item.name)) },
    ].filter((group) => group.items.length > 0);
    return (
        <PropertyShell shell={shell} tab="features">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm text-muted-foreground">
                    Turn modules on or off for this property. Changes save as soon as you flip a switch.
                </p>
                <nav aria-label="Filter features" className="flex flex-wrap gap-1.5">
                    {filters.map(({ id, label }) => (
                        <button
                            key={id}
                            type="button"
                            aria-pressed={filter === id}
                            onClick={() => setFilter(id)}
                            className="flex items-center gap-2 rounded-full border px-3 py-1.5 text-sm font-medium transition-colors hover:bg-muted aria-pressed:border-primary/30 aria-pressed:bg-primary/10 aria-pressed:text-primary"
                        >
                            {label}
                            <span className="text-xs tabular-nums opacity-70">{countOf(id)}</span>
                        </button>
                    ))}
                </nav>
            </div>
            {groups.map((group) => (
                <section key={group.title} aria-label={group.title} className="grid gap-2">
                    <div>
                        <h2 className="font-semibold">{group.title}</h2>
                        <p className="text-sm text-muted-foreground">{group.note}</p>
                    </div>
                    <ul className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                        {group.items.map((item) => (
                            <FeatureRow key={item.name} feature={item} code={code} icon={icons[item.name] ?? Boxes}>
                                {item.name === 'door-locks' && doorLocks && (
                                    <DoorLockChildren code={code} {...doorLocks} />
                                )}
                                {item.name === 'booking-engine' && bookingMode && (
                                    <BookingModeChild code={code} mode={bookingMode} />
                                )}
                                {item.name === 'ai-assistant' && aiAssistant && <AiChildren ai={aiAssistant} />}
                            </FeatureRow>
                        ))}
                    </ul>
                </section>
            ))}
            {groups.length === 0 && (
                <EmptyState
                    icon={ToggleRight}
                    title={`No features are ${filter}`}
                    description="Switch the filter to All to see every module for this property."
                />
            )}
        </PropertyShell>
    );
}
