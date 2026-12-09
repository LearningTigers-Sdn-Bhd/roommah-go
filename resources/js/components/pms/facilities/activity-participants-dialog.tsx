import { Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { BadgeData } from '@/types/pms';

export type ActivityParticipant = {
    bookingId: number;
    owner: string;
    ref: string;
    href: string;
    isEvent: boolean;
    quantity: number;
    adults: number;
    children: number;
    private: boolean;
    phone: string;
    dietary: string;
    notes: string;
    status: BadgeData;
};

export type ActivitySlot = {
    facilityId: number;
    facility: string;
    date: string;
    startsAt: string;
    endsAt: string;
    capacity: number;
    unit: string;
    booked: number;
    bookings: number;
    isSession: boolean;
    needsGuide: boolean;
    needsBoat: boolean;
    guideId: number | null;
    guideName: string;
    guideActive: boolean;
    boatId: number | null;
    boatName: string;
    boatSeats: number | null;
    boatActive: boolean;
    participants: ActivityParticipant[];
};

type Props = {
    slot: ActivitySlot | null;
    reportUrl: string;
    canReport: boolean;
    onClose: () => void;
};

export function ActivityParticipantsDialog({ slot, reportUrl, canReport, onClose }: Props) {
    return (
        <Dialog open={Boolean(slot)} onOpenChange={(open) => !open && onClose()}>
            <DialogPopup className="max-w-3xl">
                <DialogHeader>
                    <DialogTitle>
                        {slot ? `${slot.facility}, ${slot.date}, ${slot.startsAt}–${slot.endsAt}` : ''}
                    </DialogTitle>
                </DialogHeader>
                <DialogPanel className="flex flex-col gap-3">
                    {slot && (
                        <>
                            <p className="text-sm text-muted-foreground tabular-nums">
                                {slot.booked} of {slot.capacity} {slot.unit} booked
                                {slot.guideName ? ` · Guide: ${slot.guideName}` : ''}
                                {slot.boatName ? ` · Boat: ${slot.boatName}` : ''}
                            </p>
                            {slot.participants.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No one has booked this session yet.</p>
                            ) : (
                                <div className="overflow-x-auto">
                                    <Table>
                                        <TableHeader>
                                            <TableRow>
                                                <TableHead>Booking</TableHead>
                                                <TableHead>Room / type</TableHead>
                                                <TableHead>Pax</TableHead>
                                                <TableHead>Phone</TableHead>
                                                <TableHead>Remarks</TableHead>
                                                <TableHead>Status</TableHead>
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {slot.participants.map((p) => (
                                                <TableRow key={p.bookingId}>
                                                    <TableCell>
                                                        <div className="flex flex-col gap-0.5">
                                                            <Link href={p.href} className="font-medium hover:underline">
                                                                {p.owner}
                                                            </Link>
                                                            <span className="font-mono text-xs text-muted-foreground tabular-nums">
                                                                {p.ref}
                                                            </span>
                                                            {p.private && (
                                                                <Badge variant="outline" className="w-fit">
                                                                    Private
                                                                </Badge>
                                                            )}
                                                        </div>
                                                    </TableCell>
                                                    <TableCell>
                                                        {p.isEvent ? (
                                                            <Badge variant="secondary">Non-room</Badge>
                                                        ) : (
                                                            p.ref
                                                        )}
                                                    </TableCell>
                                                    <TableCell className="tabular-nums">
                                                        {p.adults}A{p.children > 0 ? ` ${p.children}C` : ''}
                                                    </TableCell>
                                                    <TableCell className="tabular-nums">{p.phone || '—'}</TableCell>
                                                    <TableCell>
                                                        <div className="flex flex-col gap-0.5 text-xs">
                                                            {p.notes && <span>{p.notes}</span>}
                                                            {p.dietary && (
                                                                <span className="text-warning">
                                                                    Dietary: {p.dietary}
                                                                </span>
                                                            )}
                                                        </div>
                                                    </TableCell>
                                                    <TableCell>
                                                        <StatusBadge badge={p.status} />
                                                    </TableCell>
                                                </TableRow>
                                            ))}
                                        </TableBody>
                                    </Table>
                                </div>
                            )}
                        </>
                    )}
                </DialogPanel>
                <DialogFooter>
                    {slot && canReport && (
                        <Link
                            href={`${reportUrl}?tab=activities&from=${slot.date}&to=${slot.date}&facilities=${slot.facilityId}`}
                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                        >
                            Open full report
                        </Link>
                    )}
                    <DialogClose render={<Button type="button" variant="outline" />}>Close</DialogClose>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
