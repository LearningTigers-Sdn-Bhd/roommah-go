import { Users } from 'lucide-react';

import type { ActivitySlot } from '@/components/pms/facilities/activity-participants-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type CrewOption = { id: number; name: string; seats?: number | null };

export type ActivitySheet = {
    date: string;
    from: string;
    to: string;
    slots: ActivitySlot[];
    guides: CrewOption[];
    boats: CrewOption[];
};

type Props = {
    sheet: ActivitySheet;
    canAssign: boolean;
    assign: (slot: ActivitySlot, guideId: number | null, boatId: number | null) => void;
    onSelect: (slot: ActivitySlot) => void;
};

export function ActivityRunSheet({ sheet, canAssign, assign, onSelect }: Props) {
    const showGuideCol = sheet.slots.some((s) => s.needsGuide || s.guideId != null);
    const showBoatCol = sheet.slots.some((s) => s.needsBoat || s.boatId != null);

    return (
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
                                                <div className="text-xs text-warning">Boat seats {slot.boatSeats}</div>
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
                                                onClick={() => onSelect(slot)}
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
    );
}
