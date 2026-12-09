import { Head, Link } from '@inertiajs/react';
import { ChevronLeft, ChevronRight, Plus } from 'lucide-react';
import { useMemo, useState } from 'react';

import { StayPeekDialog, TimelineConfirmDialog } from '@/components/pms/calendar/calendar-dialogs';
import { CalendarGrid } from '@/components/pms/calendar/calendar-grid';
import type {
    CalendarStay,
    PendingTimelineChange,
    StayCalendarData,
    TimelinePreview,
} from '@/components/pms/calendar/calendar-types';
import { addDaysISO } from '@/components/pms/calendar/calendar-types';
import { buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    calendar: StayCalendarData;
    canManage: boolean;
    canOverrideRate: boolean;
    canBlock: boolean;
    housekeepingOptions: EnumOption[];
    baseUrl: string;
};

export default function CalendarIndex({ calendar, canManage, canOverrideRate, housekeepingOptions, baseUrl }: Props) {
    const [search, setSearch] = useState('');
    const [unitTypeFilter, setUnitTypeFilter] = useState('all');
    const [statusFilter, setStatusFilter] = useState('all');
    const [showFacilities, setShowFacilities] = useState(true);
    const [peekStay, setPeekStay] = useState<CalendarStay | null>(null);
    const [pending, setPending] = useState<PendingTimelineChange | null>(null);

    const typeItems = useMemo(
        () => [
            { value: 'all', label: 'All unit types' },
            ...calendar.unitTypes.map((t) => ({ value: String(t.id), label: t.name })),
        ],
        [calendar.unitTypes],
    );
    const statusItems = useMemo(
        () => [{ value: 'all', label: 'All cleaning statuses' }, ...housekeepingOptions],
        [housekeepingOptions],
    );

    const filteredUnits = useMemo(() => {
        const q = search.trim().toLowerCase();
        return calendar.units.filter((u) => {
            if (unitTypeFilter !== 'all' && String(u.unitTypeId) !== unitTypeFilter) return false;
            if (statusFilter !== 'all' && u.housekeepingStatus !== statusFilter) return false;
            if (!q) return true;
            if (u.name.toLowerCase().includes(q) || u.unitTypeName.toLowerCase().includes(q)) return true;
            return calendar.stays.some(
                (s) =>
                    s.unitId === u.id &&
                    (s.guestName.toLowerCase().includes(q) || s.reference.toLowerCase().includes(q)),
            );
        });
    }, [calendar.units, calendar.stays, search, unitTypeFilter, statusFilter]);

    async function handleProposeChange(stay: CalendarStay, unitId: number, arrivalDate: string, departureDate: string) {
        setPending({ stay, unitId, arrivalDate, departureDate, preview: null, loading: true });
        try {
            const csrf = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
            const res = await fetch(`${baseUrl}/stays/${stay.id}/timeline-preview`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrf },
                body: JSON.stringify({ unit_id: unitId, arrival_date: arrivalDate, departure_date: departureDate }),
            });
            const data = (await res.json()) as TimelinePreview;
            setPending({ stay, unitId, arrivalDate, departureDate, preview: data, loading: false });
        } catch {
            setPending({
                stay,
                unitId,
                arrivalDate,
                departureDate,
                preview: {
                    available: false,
                    unitId,
                    unitName: '',
                    unitTypeName: '',
                    oldArrival: stay.arrivalDate,
                    oldDeparture: stay.departureDate,
                    newArrival: arrivalDate,
                    newDeparture: departureDate,
                    addedNights: 0,
                    removedNights: 0,
                    oldTotal: stay.totalAmount,
                    newTotal: stay.totalAmount,
                    priceDelta: '0.00',
                    restricted: false,
                    error: 'Could not preview this change. Try again.',
                },
                loading: false,
            });
        }
    }

    const prevStart = addDaysISO(calendar.start, -7);
    const nextStart = addDaysISO(calendar.start, 7);

    return (
        <AppLayout
            title="Stay calendar"
            actions={
                canManage ? (
                    <Link href={`${baseUrl}/stays/create`} className={buttonVariants({ size: 'sm' })}>
                        <Plus className="size-4" aria-hidden="true" />
                        New booking
                    </Link>
                ) : undefined
            }
        >
            <Head title="Stay calendar" />

            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                    <Link
                        href={`${baseUrl}/calendar?start=${prevStart}&days=${calendar.days}`}
                        aria-label="Previous week"
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        <ChevronLeft className="size-4" aria-hidden="true" />
                    </Link>
                    <Link
                        href={`${baseUrl}/calendar?start=${calendar.businessDate}&days=${calendar.days}`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        Today
                    </Link>
                    <Link
                        href={`${baseUrl}/calendar?start=${nextStart}&days=${calendar.days}`}
                        aria-label="Next week"
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        <ChevronRight className="size-4" aria-hidden="true" />
                    </Link>
                    <span className="text-sm text-muted-foreground tabular-nums">
                        {calendar.start} to {calendar.end}
                    </span>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Input
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Filter unit, guest, or ref"
                        aria-label="Filter calendar"
                        className="w-52"
                    />
                    <Select items={typeItems} value={unitTypeFilter} onValueChange={(v) => v && setUnitTypeFilter(v)}>
                        <SelectTrigger className="w-44" aria-label="Unit type filter">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {typeItems.map((item) => (
                                <SelectItem key={item.value} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                    <Select items={statusItems} value={statusFilter} onValueChange={(v) => v && setStatusFilter(v)}>
                        <SelectTrigger className="w-44" aria-label="Cleaning status filter">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {statusItems.map((item) => (
                                <SelectItem key={item.value} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                    {calendar.facilities != null && (
                        <label className="flex items-center gap-2 text-xs text-muted-foreground">
                            <input
                                type="checkbox"
                                checked={showFacilities}
                                onChange={(e) => setShowFacilities(e.target.checked)}
                            />
                            Show activities &amp; facilities
                        </label>
                    )}
                </div>
            </div>

            {filteredUnits.length === 0 ? (
                <div className="rounded-lg border bg-card p-8 text-center text-sm text-muted-foreground">
                    No units match the current filters.
                </div>
            ) : (
                <CalendarGrid
                    dates={calendar.dates}
                    businessDate={calendar.businessDate}
                    units={filteredUnits}
                    stays={calendar.stays}
                    blocks={calendar.blocks}
                    occupancy={calendar.occupancy}
                    facilities={calendar.facilities}
                    facilityCells={calendar.facilityCells}
                    showFacilities={showFacilities}
                    canManage={canManage}
                    baseUrl={baseUrl}
                    onSelectStay={setPeekStay}
                    onProposeChange={handleProposeChange}
                />
            )}

            <StayPeekDialog stay={peekStay} currency={calendar.currency} onClose={() => setPeekStay(null)} />
            <TimelineConfirmDialog
                pending={pending}
                currency={calendar.currency}
                baseUrl={baseUrl}
                canOverrideRate={canOverrideRate}
                onClose={() => setPending(null)}
            />
        </AppLayout>
    );
}
