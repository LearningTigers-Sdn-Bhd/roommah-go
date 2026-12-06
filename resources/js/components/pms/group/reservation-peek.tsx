import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { buttonVariants } from '@/components/ui/button';
import { Dialog, DialogPopup, DialogTitle } from '@/components/ui/dialog';

export type GroupBooking = { id: number; propertyCode: string; reference: string };
type Detail = GroupBooking & {
    propertyName: string;
    guest: string;
    arrival: string;
    departure: string;
    unit: string;
    guests: number;
    currency: string;
    status: string;
    roomTotal: string;
    paid: string;
    balance: string;
    bookedAt: string;
    source: string;
    email?: string;
    phone?: string;
    notes?: string;
};

export function ReservationPeek({
    base,
    selection,
    onClose,
}: {
    base: string;
    selection: GroupBooking;
    onClose: () => void;
}) {
    const [detail, setDetail] = useState<Detail>();
    const [failed, setFailed] = useState(false);
    const { id, propertyCode } = selection;
    useEffect(() => {
        const request = new AbortController();
        async function load() {
            try {
                const response = await fetch(`${base}/peek/${propertyCode}/${id}`, {
                    signal: request.signal,
                    headers: { Accept: 'application/json' },
                });
                if (!response.ok) throw new Error('Reservation unavailable');
                setDetail(await response.json());
            } catch {
                if (!request.signal.aborted) setFailed(true);
            }
        }
        void load();
        return () => request.abort();
    }, [base, id, propertyCode]);
    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) onClose();
            }}
        >
            <DialogPopup className="gap-4 p-6">
                <DialogTitle>{selection.reference}</DialogTitle>
                {failed && <p role="alert">The reservation is unavailable.</p>}
                {!failed && !detail && <p role="status">Loading reservation…</p>}
                {detail && (
                    <>
                        <p className="text-sm text-muted-foreground">
                            {detail.propertyName} · {detail.status.replaceAll('_', ' ')}
                        </p>
                        <dl className="grid grid-cols-2 gap-3 text-sm">
                            {[
                                ['Guest', detail.guest],
                                ['Email', detail.email],
                                ['Phone', detail.phone],
                                ['Booked on', detail.bookedAt],
                                ['Arrival', detail.arrival],
                                ['Departure', detail.departure],
                                ['Unit', detail.unit],
                                ['Guests', detail.guests],
                                ['Source', detail.source],
                                ['Room total', `${detail.currency} ${detail.roomTotal}`],
                                ['Paid', `${detail.currency} ${detail.paid}`],
                                ['Balance', `${detail.currency} ${detail.balance}`],
                                ['Remarks', detail.notes],
                            ]
                                .filter(([, value]) => value)
                                .map(([label, value]) => (
                                    <div key={label}>
                                        <dt className="text-muted-foreground">{label}</dt>
                                        <dd className="break-words tabular-nums">{value}</dd>
                                    </div>
                                ))}
                        </dl>
                        <Link
                            href={`/p/${propertyCode}/stays/${id}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            Open reservation
                        </Link>
                    </>
                )}
            </DialogPopup>
        </Dialog>
    );
}
