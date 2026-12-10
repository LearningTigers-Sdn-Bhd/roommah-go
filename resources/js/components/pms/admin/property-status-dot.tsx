import { toneDots } from '@/components/pms/admin/property-status-chart';
import type { BadgeData } from '@/types/pms';

// Dot and label instead of the tinted Badge, whose success and info text colours are unreadable in light mode.
export function PropertyStatusDot({ badge, pill, compact }: { badge: BadgeData; pill?: boolean; compact?: boolean }) {
    return (
        <span
            className={
                'inline-flex items-center gap-1.5 ' +
                (compact ? 'text-xs ' : 'text-sm ') +
                (pill
                    ? compact
                        ? 'rounded-full border bg-card px-2.5 py-1 font-medium'
                        : 'rounded-full border bg-card px-3 py-1.5 font-medium'
                    : '')
            }
        >
            <span aria-hidden className={'size-2 rounded-full ' + toneDots[badge.tone]} />
            {badge.label}
        </span>
    );
}
