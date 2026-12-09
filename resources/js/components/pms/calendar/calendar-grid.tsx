import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { CalendarFacilitiesSection } from './calendar-facilities';
import type {
    CalendarBlock,
    CalendarDayOccupancy,
    CalendarFacilityCell,
    CalendarFacilityRow,
    CalendarStay,
    CalendarUnit,
} from './calendar-types';
import { addDaysISO, diffDaysISO } from './calendar-types';

type Props = {
    dates: string[];
    businessDate: string;
    units: CalendarUnit[];
    stays: CalendarStay[];
    blocks: CalendarBlock[];
    occupancy: CalendarDayOccupancy[];
    facilities?: CalendarFacilityRow[] | null;
    facilityCells?: CalendarFacilityCell[];
    showFacilities?: boolean;
    canManage: boolean;
    baseUrl: string;
    onSelectStay: (stay: CalendarStay) => void;
    onProposeChange: (stay: CalendarStay, unitId: number, arrivalDate: string, departureDate: string) => void;
};

type DragMode = {
    stay: CalendarStay;
    kind: 'move' | 'resize-end' | 'resize-start';
    originUnitId: number;
};

export function CalendarGrid({
    dates,
    businessDate,
    units,
    stays,
    blocks,
    occupancy,
    facilities,
    facilityCells = [],
    showFacilities = true,
    canManage,
    baseUrl,
    onSelectStay,
    onProposeChange,
}: Props) {
    const [drag, setDrag] = useState<DragMode | null>(null);
    const windowStart = dates[0];
    const windowEnd = addDaysISO(dates[dates.length - 1], 1);

    function handleDropOnCell(targetUnitId: number, cellDate: string) {
        if (!drag) return;
        const { stay, kind } = drag;
        setDrag(null);

        if (kind === 'move') {
            if (targetUnitId === stay.unitId) return;
            onProposeChange(stay, targetUnitId, stay.arrivalDate, stay.departureDate);
            return;
        }
        if (kind === 'resize-end') {
            const newDeparture = addDaysISO(cellDate, 1);
            if (newDeparture <= stay.arrivalDate || newDeparture === stay.departureDate) return;
            onProposeChange(stay, stay.unitId, stay.arrivalDate, newDeparture);
            return;
        }
        if (kind === 'resize-start' && stay.canDragStart) {
            if (cellDate >= stay.departureDate || cellDate === stay.arrivalDate) return;
            onProposeChange(stay, stay.unitId, cellDate, stay.departureDate);
        }
    }

    return (
        <div className="overflow-x-auto rounded-lg border bg-card">
            <div
                className="grid min-w-[780px]"
                style={{ gridTemplateColumns: `200px repeat(${dates.length}, minmax(72px, 1fr))` }}
            >
                <div className="sticky left-0 z-10 border-r border-b bg-muted/40 px-3 py-2 text-xs font-medium text-muted-foreground">
                    Unit
                </div>
                {dates.map((d) => {
                    const isToday = d === businessDate;
                    const isPast = d < businessDate;
                    return (
                        <div
                            key={d}
                            className={`border-r border-b px-2 py-2 text-center text-xs tabular-nums ${
                                isToday
                                    ? 'bg-primary/10 font-semibold text-primary'
                                    : isPast
                                      ? 'bg-muted/30 text-muted-foreground'
                                      : 'bg-muted/20 text-foreground'
                            }`}
                        >
                            {d.slice(5)}
                        </div>
                    );
                })}

                {units.map((unit) => {
                    const unitStays = stays.filter((s) => s.unitId === unit.id);
                    const unitBlocks = blocks.filter((b) => b.unitId === unit.id);
                    return (
                        <div key={unit.id} className="contents">
                            <div className="sticky left-0 z-10 flex flex-col justify-center border-r border-b bg-card px-3 py-2">
                                <span className="truncate text-sm font-medium">{unit.name}</span>
                                <span className="truncate text-xs text-muted-foreground">
                                    {unit.unitTypeName} · {unit.housekeepingLabel}
                                </span>
                            </div>
                            <div
                                className="relative col-span-full grid border-b"
                                style={{
                                    gridColumn: `2 / span ${dates.length}`,
                                    gridTemplateColumns: `repeat(${dates.length}, minmax(72px, 1fr))`,
                                }}
                            >
                                {dates.map((d) => {
                                    const isPast = d < businessDate;
                                    const nextDay = addDaysISO(d, 1);
                                    const createHref = `${baseUrl}/stays/create?unit_id=${unit.id}&arrival=${d}&departure=${nextDay}`;
                                    return (
                                        <div
                                            key={d}
                                            onDragOver={(e) => {
                                                if (drag) e.preventDefault();
                                            }}
                                            onDrop={() => handleDropOnCell(unit.id, d)}
                                            className={`h-12 border-r ${isPast ? 'bg-muted/20' : ''}`}
                                        >
                                            {!isPast && canManage && (
                                                <Link
                                                    href={createHref}
                                                    aria-label={`Book ${unit.name} on ${d}`}
                                                    className="block size-full transition-colors hover:bg-primary/5"
                                                />
                                            )}
                                        </div>
                                    );
                                })}

                                {unitBlocks.map((b) => {
                                    const startIdx = Math.max(0, diffDaysISO(windowStart, b.startsOn));
                                    const endIdx = Math.min(
                                        dates.length,
                                        diffDaysISO(windowStart, addDaysISO(b.endsOn, 1)),
                                    );
                                    if (endIdx <= startIdx) return null;
                                    const leftPct = (startIdx / dates.length) * 100;
                                    const widthPct = ((endIdx - startIdx) / dates.length) * 100;
                                    return (
                                        <div
                                            key={`block-${b.id}`}
                                            title={`${b.label}: ${b.startsOn} to ${b.endsOn}`}
                                            className="pointer-events-none absolute top-1.5 bottom-1.5 flex items-center overflow-hidden rounded border border-destructive/40 bg-destructive/15 px-2 text-xs font-medium text-destructive"
                                            style={{ left: `${leftPct}%`, width: `${widthPct}%` }}
                                        >
                                            <span className="truncate">{b.label}</span>
                                        </div>
                                    );
                                })}

                                {unitStays.map((s) => {
                                    const clippedStart = s.arrivalDate < windowStart ? windowStart : s.arrivalDate;
                                    const clippedEnd = s.departureDate > windowEnd ? windowEnd : s.departureDate;
                                    const startIdx = Math.max(0, diffDaysISO(windowStart, clippedStart));
                                    if (s.dayUseLabel && s.dayUseStart != null && s.dayUseEnd != null) {
                                        return (
                                            <button
                                                key={s.id}
                                                type="button"
                                                title={`${s.guestName} · ${s.dayUseLabel}`}
                                                aria-label={`${s.guestName} · ${s.dayUseLabel}`}
                                                onClick={() => onSelectStay(s)}
                                                className="absolute bottom-1 min-w-1 truncate rounded bg-primary px-1 text-xs text-primary-foreground"
                                                style={{
                                                    left: `${((startIdx + s.dayUseStart / 1440) / dates.length) * 100}%`,
                                                    width: `${((s.dayUseEnd - s.dayUseStart) / 1440 / dates.length) * 100}%`,
                                                }}
                                            >
                                                {s.guestName}
                                            </button>
                                        );
                                    }
                                    const endIdx = Math.min(dates.length, diffDaysISO(windowStart, clippedEnd));
                                    if (endIdx <= startIdx) return null;
                                    const leftPct = (startIdx / dates.length) * 100;
                                    const widthPct = ((endIdx - startIdx) / dates.length) * 100;
                                    const draggable = canManage && s.canEdit;

                                    return (
                                        <div
                                            key={`stay-${s.id}`}
                                            draggable={draggable}
                                            onDragStart={() =>
                                                draggable && setDrag({ stay: s, kind: 'move', originUnitId: s.unitId })
                                            }
                                            onDragEnd={() => setDrag(null)}
                                            className="absolute top-1.5 bottom-1.5 flex items-center overflow-hidden rounded border border-primary/40 bg-primary/15 text-xs text-foreground shadow-xs"
                                            style={{ left: `${leftPct}%`, width: `${widthPct}%` }}
                                        >
                                            {draggable && s.canDragStart && (
                                                <span
                                                    draggable
                                                    onDragStart={(e) => {
                                                        e.stopPropagation();
                                                        setDrag({
                                                            stay: s,
                                                            kind: 'resize-start',
                                                            originUnitId: s.unitId,
                                                        });
                                                    }}
                                                    title="Drag to change arrival date"
                                                    className="h-full w-2 shrink-0 cursor-ew-resize bg-primary/30"
                                                />
                                            )}
                                            <button
                                                type="button"
                                                onClick={() => onSelectStay(s)}
                                                className="flex min-w-0 flex-1 items-center gap-1.5 truncate px-2 text-left font-medium"
                                            >
                                                <span className="truncate">{s.guestName}</span>
                                                <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
                                                    {s.reference}
                                                </span>
                                            </button>
                                            {draggable && (
                                                <span
                                                    draggable
                                                    onDragStart={(e) => {
                                                        e.stopPropagation();
                                                        setDrag({
                                                            stay: s,
                                                            kind: 'resize-end',
                                                            originUnitId: s.unitId,
                                                        });
                                                    }}
                                                    title="Drag to extend or shorten stay"
                                                    className="h-full w-2 shrink-0 cursor-ew-resize bg-primary/30"
                                                />
                                            )}
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    );
                })}

                {showFacilities && facilities && facilities.length > 0 && (
                    <CalendarFacilitiesSection
                        dates={dates}
                        facilities={facilities}
                        cells={facilityCells}
                        baseUrl={baseUrl}
                    />
                )}

                <div className="sticky left-0 z-10 border-r bg-muted/40 px-3 py-2 text-xs font-medium text-muted-foreground">
                    Occupancy
                </div>
                {occupancy.map((day) => (
                    <div
                        key={`occ-${day.date}`}
                        className="border-r bg-muted/20 px-1 py-2 text-center text-[11px] text-muted-foreground tabular-nums"
                    >
                        <div className="font-medium text-foreground">{day.occupancyPct}%</div>
                        <div>
                            {day.available}/{day.total}
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}
