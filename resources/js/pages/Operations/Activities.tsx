import { Head, Link, router, usePage } from '@inertiajs/react';
import { ChevronLeft, ChevronRight, Users } from 'lucide-react';
import { useState } from 'react';

import { addDaysISO } from '@/components/pms/calendar/calendar-types';
import {
    ActivityParticipantsDialog,
    type ActivitySlot,
} from '@/components/pms/facilities/activity-participants-dialog';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type CrewOption = { id: number; name: string; seats?: number | null };

type Props = {
    sheet: {
        date: string;
        slots: ActivitySlot[];
        guides: CrewOption[];
        boats: CrewOption[];
    };
    businessDate: string;
    canAssign: boolean;
    canReport: boolean;
    urls: { index: string; report: string };
};

export default function ActivitiesRunSheet({ sheet, businessDate, canAssign, canReport, urls }: Props) {
    const [selectedSlot, setSelectedSlot] = useState<ActivitySlot | null>(null);
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError = page.props.errors?.facility;

    function assign(slot: ActivitySlot, guideId: number | null, boatId: number | null) {
        router.put(
            `${urls.index}/${slot.facilityId}/crew`,
            {
                date: slot.date,
                starts_at: slot.startsAt,
                ends_at: slot.endsAt,
                facility_guide_id: guideId,
                facility_boat_id: boatId,
            },
            { preserveScroll: true },
        );
    }

    const showGuideCol = sheet.slots.some((s) => s.needsGuide || s.guideId != null);
    const showBoatCol = sheet.slots.some((s) => s.needsBoat || s.boatId != null);
    const prevDate = addDaysISO(sheet.date, -1);
    const nextDate = addDaysISO(sheet.date, 1);

    return (
        <AppLayout
            title="Activity calendar"
            actions={
                canReport ? (
                    <Link
                        href={`${urls.report}?tab=activities&from=${sheet.date}&to=${sheet.date}`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        Open full report
                    </Link>
                ) : undefined
            }
        >
            <Head title={`Activity calendar · ${sheet.date}`} />
            <div className="flex flex-wrap items-center gap-2">
                <Link
                    href={`${urls.index}?date=${prevDate}`}
                    aria-label="Previous day"
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    <ChevronLeft className="size-4" aria-hidden="true" />
                </Link>
                <Input
                    type="date"
                    aria-label="Run sheet date"
                    value={sheet.date}
                    className="w-44"
                    onChange={(e) => e.target.value && router.get(urls.index, { date: e.target.value })}
                />
                <Link
                    href={`${urls.index}?date=${nextDate}`}
                    aria-label="Next day"
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    <ChevronRight className="size-4" aria-hidden="true" />
                </Link>
                {sheet.date !== businessDate && (
                    <Link
                        href={`${urls.index}?date=${businessDate}`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        Today
                    </Link>
                )}
            </div>
            {actionError && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2 text-sm text-destructive"
                >
                    {actionError}
                </div>
            )}
            <Card>
                <CardContent className="pt-6">
                    {sheet.slots.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            No activity sessions on this day. Add sessions in Settings › Activities, or book one for a
                            guest.
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Time</TableHead>
                                    <TableHead>Activity</TableHead>
                                    <TableHead>Booked</TableHead>
                                    {showGuideCol && <TableHead>Guide</TableHead>}
                                    {showBoatCol && <TableHead>Boat</TableHead>}
                                    <TableHead className="text-right">Participants</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {sheet.slots.map((slot) => {
                                    const guideItems = [
                                        { value: '', label: 'Not set' },
                                        ...sheet.guides.map((g) => ({ value: String(g.id), label: g.name })),
                                        ...(slot.guideId && !slot.guideActive
                                            ? [{ value: String(slot.guideId), label: `${slot.guideName} (off)` }]
                                            : []),
                                    ];
                                    const boatItems = [
                                        { value: '', label: 'Not set' },
                                        ...sheet.boats.map((b) => ({
                                            value: String(b.id),
                                            label: b.seats ? `${b.name} (${b.seats} seats)` : b.name,
                                        })),
                                        ...(slot.boatId && !slot.boatActive
                                            ? [{ value: String(slot.boatId), label: `${slot.boatName} (off)` }]
                                            : []),
                                    ];
                                    const overBoat = slot.boatSeats != null && slot.booked > slot.boatSeats;
                                    const overCap = slot.booked > slot.capacity;
                                    return (
                                        <TableRow key={`${slot.facilityId}-${slot.startsAt}-${slot.endsAt}`}>
                                            <TableCell className="tabular-nums">
                                                {slot.startsAt}–{slot.endsAt}
                                            </TableCell>
                                            <TableCell>
                                                <div className="flex items-center gap-2 font-medium">
                                                    <span>{slot.facility}</span>
                                                    {!slot.isSession && <Badge variant="outline">Other time</Badge>}
                                                </div>
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                <div className={overCap ? 'font-medium text-warning' : undefined}>
                                                    {slot.booked} / {slot.capacity} {slot.unit}
                                                </div>
                                                {overBoat && (
                                                    <div className="text-xs text-warning">
                                                        Boat seats {slot.boatSeats}
                                                    </div>
                                                )}
                                            </TableCell>
                                            {showGuideCol && (
                                                <TableCell>
                                                    {canAssign && (slot.needsGuide || slot.guideId != null) ? (
                                                        <Select
                                                            items={guideItems}
                                                            value={slot.guideId ? String(slot.guideId) : ''}
                                                            onValueChange={(v) =>
                                                                assign(slot, v ? Number(v) : null, slot.boatId)
                                                            }
                                                        >
                                                            <SelectTrigger
                                                                className="w-44"
                                                                aria-label={`Guide for ${slot.facility}`}
                                                            >
                                                                <SelectValue />
                                                            </SelectTrigger>
                                                            <SelectPopup>
                                                                {guideItems.map((o) => (
                                                                    <SelectItem key={o.value} value={o.value}>
                                                                        {o.label}
                                                                    </SelectItem>
                                                                ))}
                                                            </SelectPopup>
                                                        </Select>
                                                    ) : (
                                                        <span className="text-sm text-muted-foreground">
                                                            {slot.guideName || '—'}
                                                        </span>
                                                    )}
                                                </TableCell>
                                            )}
                                            {showBoatCol && (
                                                <TableCell>
                                                    {canAssign && (slot.needsBoat || slot.boatId != null) ? (
                                                        <Select
                                                            items={boatItems}
                                                            value={slot.boatId ? String(slot.boatId) : ''}
                                                            onValueChange={(v) =>
                                                                assign(slot, slot.guideId, v ? Number(v) : null)
                                                            }
                                                        >
                                                            <SelectTrigger
                                                                className="w-48"
                                                                aria-label={`Boat for ${slot.facility}`}
                                                            >
                                                                <SelectValue />
                                                            </SelectTrigger>
                                                            <SelectPopup>
                                                                {boatItems.map((o) => (
                                                                    <SelectItem key={o.value} value={o.value}>
                                                                        {o.label}
                                                                    </SelectItem>
                                                                ))}
                                                            </SelectPopup>
                                                        </Select>
                                                    ) : (
                                                        <span className="text-sm text-muted-foreground">
                                                            {slot.boatName || '—'}
                                                        </span>
                                                    )}
                                                </TableCell>
                                            )}
                                            <TableCell className="text-right">
                                                <Button
                                                    type="button"
                                                    size="sm"
                                                    variant="outline"
                                                    onClick={() => setSelectedSlot(slot)}
                                                >
                                                    <Users className="size-4" aria-hidden="true" />
                                                    {slot.bookings}
                                                </Button>
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
            <ActivityParticipantsDialog
                slot={selectedSlot}
                reportUrl={urls.report}
                canReport={canReport}
                onClose={() => setSelectedSlot(null)}
            />
        </AppLayout>
    );
}
