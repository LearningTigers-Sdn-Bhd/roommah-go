import { Link } from '@inertiajs/react';
import { ChevronDown, ChevronRight, Package, Users } from 'lucide-react';
import { useMemo, useState } from 'react';

import type { CalendarFacilityCell, CalendarFacilityRow } from './calendar-types';

type Props = {
    dates: string[];
    facilities: CalendarFacilityRow[];
    cells: CalendarFacilityCell[];
    baseUrl: string;
};

export function CalendarFacilitiesSection({ dates, facilities, cells, baseUrl }: Props) {
    const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
    const cellMap = useMemo(() => {
        const map = new Map<string, CalendarFacilityCell>();
        for (const c of cells) map.set(`${c.facilityId}:${c.date}`, c);
        return map;
    }, [cells]);

    const groups = useMemo(() => {
        const acts = facilities.filter((f) => f.kind === 'activity');
        const facs = facilities.filter((f) => f.kind === 'facility');
        return [
            { key: 'activities', label: 'Activities', rows: acts },
            { key: 'facilities', label: 'Facilities', rows: facs },
        ].filter((g) => g.rows.length > 0);
    }, [facilities]);

    if (groups.length === 0) return null;

    return (
        <>
            {groups.map((group) => {
                const isCollapsed = Boolean(collapsed[group.key]);
                return (
                    <div key={group.key} className="contents">
                        <div className="sticky left-0 z-10 border-r border-b bg-muted/40 px-3 py-1.5">
                            <button
                                type="button"
                                onClick={() => setCollapsed((p) => ({ ...p, [group.key]: !p[group.key] }))}
                                className="flex w-full items-center gap-1.5 text-left text-xs font-semibold text-muted-foreground"
                            >
                                {isCollapsed ? (
                                    <ChevronRight className="size-3.5" aria-hidden="true" />
                                ) : (
                                    <ChevronDown className="size-3.5" aria-hidden="true" />
                                )}
                                <span>{group.label}</span>
                                {isCollapsed && <span className="tabular-nums">({group.rows.length})</span>}
                            </button>
                        </div>
                        <div className="border-b bg-muted/20" style={{ gridColumn: `2 / span ${dates.length}` }} />
                        {!isCollapsed &&
                            group.rows.map((row) => {
                                const unit =
                                    row.bookedBy === 'person' ? 'people' : row.capacity === 1 ? 'item' : 'items';
                                const Icon = row.bookedBy === 'person' ? Users : Package;
                                return (
                                    <div key={`fac-${row.id}`} className="contents">
                                        <div className="sticky left-0 z-10 flex flex-col justify-center border-r border-b bg-card px-3 py-2">
                                            <span className="truncate text-sm font-medium">{row.name}</span>
                                            <span className="truncate text-xs text-muted-foreground tabular-nums">
                                                {row.capacity} {unit}
                                            </span>
                                        </div>
                                        {dates.map((d) => {
                                            const cell = cellMap.get(`${row.id}:${d}`);
                                            const href = `${baseUrl}/reports/facility-bookings?from=${d}&to=${d}&facilities=${row.id}`;
                                            return (
                                                <div
                                                    key={`${row.id}-${d}`}
                                                    className="flex h-12 items-center border-r border-b p-1"
                                                >
                                                    {cell && (
                                                        <Link
                                                            href={href}
                                                            title={
                                                                cell.booked > 0
                                                                    ? `${row.name} · ${cell.booked}/${row.capacity}${cell.tentative > 0 ? ` · ${cell.tentative} tentative` : ''}`
                                                                    : `${row.name} · ${cell.tentative} tentative`
                                                            }
                                                            className={`flex size-full items-center justify-center gap-1 rounded px-1.5 text-xs font-medium tabular-nums ${
                                                                cell.booked === 0
                                                                    ? 'border border-dashed border-muted-foreground/40 bg-muted/40 text-muted-foreground'
                                                                    : cell.full
                                                                      ? 'border border-warning/50 bg-warning/15 text-foreground'
                                                                      : 'border border-primary/40 bg-primary/15 text-foreground'
                                                            }`}
                                                        >
                                                            <Icon className="size-3 shrink-0" aria-hidden="true" />
                                                            {cell.booked > 0 ? (
                                                                <span className="truncate">
                                                                    {cell.booked}/{row.capacity}
                                                                    {cell.full ? ' Full' : ''}
                                                                </span>
                                                            ) : (
                                                                <span className="truncate">{cell.tentative} hold</span>
                                                            )}
                                                        </Link>
                                                    )}
                                                </div>
                                            );
                                        })}
                                    </div>
                                );
                            })}
                    </div>
                );
            })}
        </>
    );
}
