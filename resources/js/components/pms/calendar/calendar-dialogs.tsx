import { Form, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import type { CalendarStay, PendingTimelineChange } from './calendar-types';

type PeekProps = {
    stay: CalendarStay | null;
    currency: string;
    onClose: () => void;
};

export function StayPeekDialog({ stay, currency, onClose }: PeekProps) {
    return (
        <Dialog open={stay !== null} onOpenChange={(open) => !open && onClose()}>
            <DialogContent>
                {stay && (
                    <>
                        <DialogHeader>
                            <DialogTitle>{stay.guestName}</DialogTitle>
                            <DialogDescription className="tabular-nums">
                                {stay.reference} · {stay.arrivalDate}{' '}
                                {stay.dayUseLabel ?? `to ${stay.departureDate} (${stay.nights} nights)`}
                            </DialogDescription>
                        </DialogHeader>
                        <div className="flex flex-col gap-3 text-sm">
                            <div className="flex items-center justify-between">
                                <span className="text-muted-foreground">Status</span>
                                <StatusBadge badge={stay.status} />
                            </div>
                            <div className="flex items-center justify-between tabular-nums">
                                <span className="text-muted-foreground">Guests</span>
                                <span>
                                    {stay.adults} adult(s)
                                    {stay.children > 0 ? `, ${stay.children} child(ren)` : ''}
                                </span>
                            </div>
                            <div className="flex items-center justify-between tabular-nums">
                                <span className="text-muted-foreground">Stay total</span>
                                <span>
                                    {currency} {stay.totalAmount}
                                </span>
                            </div>
                            <div className="flex items-center justify-between tabular-nums">
                                <span className="text-muted-foreground">Folio balance</span>
                                <span className={stay.balanceDue ? 'font-medium text-warning' : ''}>
                                    {currency} {stay.folioBalance}
                                </span>
                            </div>
                        </div>
                        <DialogFooter>
                            <Link href={stay.stayUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                Open stay
                            </Link>
                            <Link href={stay.folioUrl} className={buttonVariants({ size: 'sm' })}>
                                Open folio
                            </Link>
                        </DialogFooter>
                    </>
                )}
            </DialogContent>
        </Dialog>
    );
}

type ConfirmProps = {
    pending: PendingTimelineChange | null;
    currency: string;
    baseUrl: string;
    canOverrideRate: boolean;
    onClose: () => void;
};

export function TimelineConfirmDialog({ pending, currency, baseUrl, canOverrideRate, onClose }: ConfirmProps) {
    const preview = pending?.preview ?? null;
    const blocked = preview !== null && (!preview.available || (preview.restricted && !canOverrideRate));

    return (
        <Dialog open={pending !== null} onOpenChange={(open) => !open && onClose()}>
            <DialogContent>
                {pending && (
                    <>
                        <DialogHeader>
                            <DialogTitle>Confirm timeline change</DialogTitle>
                            <DialogDescription>
                                {pending.stay.reference} · {pending.stay.guestName}
                            </DialogDescription>
                        </DialogHeader>
                        {pending.loading ? (
                            <p className="py-4 text-sm text-muted-foreground">Checking availability and rates...</p>
                        ) : preview?.error ? (
                            <p className="rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
                                {preview.error}
                            </p>
                        ) : preview ? (
                            <Form
                                action={`${baseUrl}/stays/${pending.stay.id}/timeline`}
                                method="put"
                                onSuccess={onClose}
                                className="flex flex-col gap-4"
                            >
                                {({ processing, errors }) => (
                                    <>
                                        <input type="hidden" name="unit_id" value={pending.unitId} />
                                        <input type="hidden" name="arrival_date" value={pending.arrivalDate} />
                                        <input type="hidden" name="departure_date" value={pending.departureDate} />

                                        <div className="flex flex-col gap-2 rounded-md border p-3 text-sm tabular-nums">
                                            <div className="flex justify-between">
                                                <span className="text-muted-foreground">Target unit</span>
                                                <span className="font-medium">
                                                    {preview.unitName} ({preview.unitTypeName})
                                                </span>
                                            </div>
                                            <div className="flex justify-between">
                                                <span className="text-muted-foreground">Dates</span>
                                                <span>
                                                    {preview.newArrival} to {preview.newDeparture}
                                                </span>
                                            </div>
                                            <div className="flex justify-between">
                                                <span className="text-muted-foreground">Total ({currency})</span>
                                                <span>
                                                    {preview.oldTotal} to {preview.newTotal} (delta {preview.priceDelta}
                                                    )
                                                </span>
                                            </div>
                                        </div>

                                        {preview.restricted && (
                                            <div className="flex flex-col gap-2 rounded-md border border-warning/40 bg-warning/10 p-3 text-sm">
                                                <p className="font-medium">Rate restrictions triggered:</p>
                                                <ul className="list-disc pl-5 text-xs">
                                                    {(preview.restrictions ?? []).map((v) => (
                                                        <li key={`${v.code}-${v.date}`}>{v.message}</li>
                                                    ))}
                                                </ul>
                                                {canOverrideRate ? (
                                                    <div className="flex flex-col gap-1">
                                                        <Label htmlFor="restriction_override_reason">
                                                            Override reason
                                                        </Label>
                                                        <Input
                                                            id="restriction_override_reason"
                                                            name="restriction_override_reason"
                                                            placeholder="Manager approved extension"
                                                            required
                                                        />
                                                        {errors.restriction_override_reason && (
                                                            <p className="text-xs text-destructive">
                                                                {errors.restriction_override_reason}
                                                            </p>
                                                        )}
                                                    </div>
                                                ) : (
                                                    <p className="text-xs text-destructive">
                                                        You do not have permission to override rate restrictions.
                                                    </p>
                                                )}
                                            </div>
                                        )}

                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="timeline_reason">Reason (optional)</Label>
                                            <Input
                                                id="timeline_reason"
                                                name="reason"
                                                placeholder="Guest requested extension or unit change"
                                            />
                                        </div>

                                        {(errors.unit_id || errors.departure_date) && (
                                            <p className="text-xs text-destructive">
                                                {errors.unit_id || errors.departure_date}
                                            </p>
                                        )}

                                        <DialogFooter>
                                            <Button type="button" variant="outline" onClick={onClose}>
                                                Cancel
                                            </Button>
                                            <Button type="submit" disabled={blocked} loading={processing}>
                                                Save change
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        ) : null}
                    </>
                )}
            </DialogContent>
        </Dialog>
    );
}
