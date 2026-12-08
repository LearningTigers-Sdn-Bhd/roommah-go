import { Form, Link } from '@inertiajs/react';

import { BookingGuests, type BookingGuest } from '@/components/pms/company-portal/booking-guests';
import { PortalStats, PortalTable } from '@/components/pms/company-portal/portal-tables';
import { ProofForm, ProofList, type Bank, type Proof } from '@/components/pms/company-portal/proofs';
import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';
import type { EnumOption } from '@/types/pms';

type Unit = { id: number; name: string; guest: string; adults: number; children: number; status: string };
type Schedule = {
    total: string;
    paid: string;
    left_to_pay: string;
    stages: { kind: string; label: string; amount: string; due_at: string; status: string; status_label: string }[];
};

export default function Booking({
    id,
    reference,
    bookingName,
    externalReference,
    tab,
    units,
    guests,
    editable,
    identityTypes = [],
    schedule,
    proofs,
    slips,
    banks,
    canUpload,
    canCancel,
    freeCancel,
    cancellationRequested,
}: {
    id: number;
    reference: string;
    bookingName?: string;
    externalReference: string | null;
    tab: 'units' | 'guests' | 'payments';
    identityTypes?: EnumOption[];
    units?: Unit[];
    guests?: BookingGuest[];
    editable?: Record<string, boolean>;
    schedule?: Schedule;
    proofs?: Proof[];
    slips?: Proof[];
    banks?: Bank[];
    canUpload: boolean;
    canCancel: boolean;
    freeCancel: boolean;
    cancellationRequested: boolean;
}) {
    const { base, currency } = usePortalProperty();
    const path = `${base}/bookings/${id}`;
    return (
        <PortalLayout
            title={reference}
            actions={
                <Link href={base + '/bookings'} className={buttonVariants({ variant: 'outline' })}>
                    All bookings
                </Link>
            }
        >
            {bookingName && <p className="font-medium">{bookingName}</p>}
            {externalReference && <p className="text-sm text-muted-foreground">Your reference {externalReference}</p>}
            <nav aria-label="Booking sections" className="flex flex-wrap gap-1 border-b pb-2">
                {(
                    [
                        ['units', 'Units', ''],
                        ['guests', 'Guests', '/guests'],
                        ['payments', 'Payments', '/payments'],
                    ] as const
                ).map(([key, label, suffix]) => (
                    <Link
                        key={key}
                        href={path + suffix}
                        aria-current={tab === key ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: tab === key ? 'secondary' : 'ghost' })}
                    >
                        {label}
                    </Link>
                ))}
            </nav>
            {tab === 'units' && (
                <>
                    <PortalTable
                        columns={['Unit type', 'Lead guest', 'Adults', 'Children', 'Status']}
                        empty="No units to show."
                        rows={(units ?? []).map((unit) => ({
                            key: unit.id,
                            cells: [unit.name, unit.guest, unit.adults, unit.children, unit.status],
                        }))}
                    />
                    {cancellationRequested && (
                        <p role="status" className="text-sm">
                            Cancellation requested. The property will review your request.
                        </p>
                    )}
                    {canCancel && (freeCancel || !cancellationRequested) && (
                        <CancelBooking path={path} free={freeCancel} />
                    )}
                </>
            )}
            {tab === 'guests' && (
                <BookingGuests
                    path={path + '/guests'}
                    guests={guests ?? []}
                    editable={editable ?? {}}
                    identityTypes={identityTypes}
                />
            )}
            {tab === 'payments' && schedule && (
                <>
                    <PortalStats
                        items={[
                            ['Total', `${currency} ${schedule.total}`],
                            ['Paid', `${currency} ${schedule.paid}`],
                            ['Left to pay', `${currency} ${schedule.left_to_pay}`],
                        ]}
                    />
                    {!!schedule.stages?.length && (
                        <PortalTable
                            columns={['Payment', `Amount (${currency})`, 'Due', 'Status']}
                            empty="No scheduled payments."
                            rows={schedule.stages.map((stage) => ({
                                key: stage.kind,
                                cells: [
                                    stage.label,
                                    stage.amount,
                                    new Date(stage.due_at).toLocaleDateString(),
                                    stage.status_label,
                                ],
                            }))}
                        />
                    )}
                    {canUpload && (
                        <ProofForm action={path + '/payment-proofs'} banks={banks ?? []} currency={currency} />
                    )}
                    {!!proofs?.length && (
                        <ProofList action={path + '/payment-proofs'} proofs={proofs} currency={currency} />
                    )}
                    {!!slips?.length && (
                        <ProofList action={base + '/statements/payment-slips'} proofs={slips} currency={currency} />
                    )}
                </>
            )}
        </PortalLayout>
    );
}

function CancelBooking({ path, free }: { path: string; free: boolean }) {
    const title = free ? 'Cancel booking' : 'Request cancellation';
    return (
        <Dialog>
            <DialogTrigger render={<Button className="self-start" variant="destructive-outline" />}>
                {title}
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{title}?</DialogTitle>
                    <DialogDescription>
                        {free
                            ? 'This cancels every unit in the booking without a cancellation fee.'
                            : 'The booking stays confirmed until the property responds.'}
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <DialogClose render={<Button variant="outline" />}>Keep booking</DialogClose>
                    <Form method="post" action={path + (free ? '/cancel' : '/cancellation-requests')}>
                        {({ processing, errors }) => (
                            <>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    {title}
                                </Button>
                                {errors.cancellation && (
                                    <p role="alert" className="text-sm text-destructive">
                                        {errors.cancellation}
                                    </p>
                                )}
                            </>
                        )}
                    </Form>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
