import { Head, Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import { FacilityBookingDialog } from '@/components/pms/facilities/facility-booking-dialog';
import { FacilityBookingsTable } from '@/components/pms/facilities/facility-bookings-table';
import type { ChargeToOption, FacilityBookingRow, FacilityOption } from '@/components/pms/facilities/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    stay: {
        id: number;
        reference: string;
        guestName: string;
        arrivalDate: string;
        departureDate: string;
        status: BadgeData;
        live: boolean;
    };
    bookings: FacilityBookingRow[];
    facilities: FacilityOption[];
    chargeToOptions: ChargeToOption[];
    defaultDate: string;
    currency: string;
    canBook: boolean;
    canPost: boolean;
    urls: {
        stay: string;
        folio: string;
        book: string;
        quote: string;
        base: string;
    };
};

export default function StayFacilities({
    stay,
    bookings,
    facilities,
    chargeToOptions,
    defaultDate,
    currency,
    canBook,
    canPost,
    urls,
}: Props) {
    const [open, setOpen] = useState(false);
    const [editing, setEditing] = useState<FacilityBookingRow | null>(null);
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError = page.props.errors?.facility;

    function openCreate() {
        setEditing(null);
        setOpen(true);
    }

    function openEdit(row: FacilityBookingRow) {
        setEditing(row);
        setOpen(true);
    }

    return (
        <AppLayout
            title={`Activities & facilities · ${stay.reference}`}
            actions={
                <div className="flex flex-wrap gap-2">
                    <Link href={urls.stay} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Stay details
                    </Link>
                    <Link href={urls.folio} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Folio
                    </Link>
                    {canBook && facilities.length > 0 && (
                        <Button type="button" size="sm" onClick={openCreate}>
                            <Plus className="size-4" aria-hidden="true" />
                            Book
                        </Button>
                    )}
                </div>
            }
        >
            <Head title={`Activities & facilities · ${stay.reference}`} />
            {actionError && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2 text-sm text-destructive"
                >
                    {actionError}
                </div>
            )}
            <Card>
                <CardHeader>
                    <div className="flex flex-wrap items-center gap-2">
                        <CardTitle>{stay.guestName || stay.reference}</CardTitle>
                        <StatusBadge badge={stay.status} />
                    </div>
                    <CardDescription className="tabular-nums">
                        {stay.reference} · {stay.arrivalDate} – {stay.departureDate}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <FacilityBookingsTable
                        rows={bookings}
                        currency={currency}
                        baseUrl={urls.base}
                        showChargeTo
                        canBook={canBook}
                        canPost={canPost}
                        emptyText="No bookings yet. Book an activity, the hall or a BBQ pit for this reservation."
                        onEdit={openEdit}
                    />
                </CardContent>
            </Card>
            <FacilityBookingDialog
                open={open}
                onOpenChange={setOpen}
                bookUrl={urls.book}
                quoteUrl={urls.quote}
                currency={currency}
                defaultDate={defaultDate}
                facilities={facilities}
                stayId={stay.id}
                chargeToOptions={chargeToOptions}
                editing={editing}
            />
        </AppLayout>
    );
}
