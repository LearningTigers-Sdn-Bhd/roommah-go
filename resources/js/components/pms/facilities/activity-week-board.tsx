import { addDaysISO } from '@/components/pms/calendar/calendar-types';
import type { ActivitySlot } from '@/components/pms/facilities/activity-participants-dialog';
import type { ActivitySheet } from '@/components/pms/facilities/activity-run-sheet';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type Props = {
    sheet: ActivitySheet;
    businessDate: string;
    onSelect: (slot: ActivitySlot) => void;
};

const dayLabel = new Intl.DateTimeFormat('en-GB', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
});

export function ActivityWeekBoard({ sheet, businessDate, onSelect }: Props) {
    if (sheet.slots.length === 0) {
        return (
            <Card>
                <CardContent className="pt-6 text-sm text-muted-foreground">
                    No activity sessions this week. Add sessions in Settings › Activities, or book one for a guest.
                </CardContent>
            </Card>
        );
    }
    const days = Array.from({ length: 7 }, (_, i) => addDaysISO(sheet.from, i));
    const times = [...new Set(sheet.slots.map((slot) => slot.startsAt))].sort();

    return (
        <Card>
            <CardContent className="overflow-x-auto pt-6">
                <Table className="min-w-4xl table-fixed">
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-16">Time</TableHead>
                            {days.map((day) => (
                                <TableHead
                                    key={day}
                                    aria-current={day === businessDate ? 'date' : undefined}
                                    className={day === businessDate ? 'font-semibold text-foreground' : undefined}
                                >
                                    {dayLabel.format(new Date(`${day}T00:00:00Z`))}
                                </TableHead>
                            ))}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {times.map((time) => (
                            <TableRow key={time}>
                                <TableHead scope="row" className="align-top tabular-nums">
                                    {time}
                                </TableHead>
                                {days.map((day) => (
                                    <TableCell key={day} className="align-top whitespace-normal">
                                        <div className="grid gap-1.5">
                                            {sheet.slots
                                                .filter((slot) => slot.date === day && slot.startsAt === time)
                                                .map((slot) => (
                                                    <SlotCard
                                                        key={`${slot.facilityId}-${slot.endsAt}`}
                                                        slot={slot}
                                                        onSelect={onSelect}
                                                    />
                                                ))}
                                        </div>
                                    </TableCell>
                                ))}
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </CardContent>
        </Card>
    );
}

function SlotCard({ slot, onSelect }: { slot: ActivitySlot; onSelect: (slot: ActivitySlot) => void }) {
    const missing = [
        slot.booked > 0 && slot.needsGuide && slot.guideId === null && 'No guide',
        slot.booked > 0 && slot.needsBoat && slot.boatId === null && 'No boat',
    ].filter(Boolean);
    const crew = [slot.guideName, slot.boatName].filter(Boolean);

    return (
        <button
            type="button"
            onClick={() => onSelect(slot)}
            className="grid gap-0.5 rounded-md border bg-card p-2 text-left text-xs hover:bg-muted/50"
        >
            <span className="font-medium">{slot.facility}</span>
            <span className="tabular-nums">
                {slot.startsAt}–{slot.endsAt}
            </span>
            <span className={`tabular-nums ${slot.booked > slot.capacity ? 'font-medium text-warning' : ''}`}>
                {slot.booked} / {slot.capacity} {slot.unit}
            </span>
            {crew.length > 0 && <span className="text-muted-foreground">{crew.join(' · ')}</span>}
            {missing.length > 0 && <span className="font-medium text-warning">{missing.join(' · ')}</span>}
        </button>
    );
}
