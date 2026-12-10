import { Form, Head, Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState } from 'react';

import type { FolioEInvoiceProps } from '@/components/pms/einvoice/folio-einvoice';
import { EventEditDialog } from '@/components/pms/facilities/event-edit-dialog';
import { EventFolioCard } from '@/components/pms/facilities/event-folio-card';
import { FacilityBookingDialog } from '@/components/pms/facilities/facility-booking-dialog';
import { FacilityBookingsTable } from '@/components/pms/facilities/facility-bookings-table';
import type { FacilityBookingRow, FacilityOption } from '@/components/pms/facilities/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData, ChargeItemOption, EnumOption, FolioStatement, PaymentMethodOption } from '@/types/pms';

type Option = { id: number; name: string };

type Props = {
    event: {
        id: number;
        number: string;
        name: string;
        starts_on: string;
        ends_on: string;
        status: string;
        payer_guest_id: number | null;
        payer_company_id: number | null;
        notes: string | null;
    };
    statusBadge: BadgeData;
    payer: { name: string; phone: string | null; kind: string };
    folio: FolioStatement;
    einvoice: FolioEInvoiceProps | null;
    bookings: FacilityBookingRow[];
    facilities: FacilityOption[];
    chargeItems: ChargeItemOption[];
    paymentMethods: PaymentMethodOption[];
    paymentPurposes: EnumOption[];
    guests: Option[];
    companies: Option[];
    businessDate: string;
    currency: string;
    can: {
        manage: boolean;
        book: boolean;
        postCharge: boolean;
        postBooking: boolean;
        recordPayment: boolean;
        reverse: boolean;
        close: boolean;
        reopen: boolean;
        settleCityLedger: boolean;
        company: boolean;
    };
    urls: {
        index: string;
        update: string;
        confirm: string;
        cancel: string;
        postCharge: string;
        payment: string;
        close: string;
        reopen: string;
        cityLedger: string;
        book: string;
        quote: string;
        base: string;
    };
};

export default function EventShow(props: Props) {
    const { event, statusBadge, payer, folio, bookings, facilities, can, urls } = props;
    const [openBook, setOpenBook] = useState(false);
    const [editing, setEditing] = useState<FacilityBookingRow | null>(null);
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError = page.props.errors?.facility;
    const isOpen = event.status === 'tentative' || event.status === 'confirmed';

    return (
        <AppLayout
            title={event.name}
            actions={
                <div className="flex flex-wrap gap-2">
                    {can.manage && isOpen && (
                        <EventEditDialog
                            updateUrl={urls.update}
                            event={event}
                            guests={props.guests}
                            companies={props.companies}
                            canCompany={can.company}
                        />
                    )}
                    {can.manage && event.status === 'tentative' && (
                        <Form action={urls.confirm} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" loading={processing}>
                                    Confirm event
                                </Button>
                            )}
                        </Form>
                    )}
                    {can.manage && isOpen && (
                        <Form action={urls.cancel} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Cancel event
                                </Button>
                            )}
                        </Form>
                    )}
                    <Link href={urls.index} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        All events
                    </Link>
                </div>
            }
        >
            <Head title={`${event.name} · ${event.number}`} />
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
                        <CardTitle>{event.name}</CardTitle>
                        <StatusBadge badge={statusBadge} />
                    </div>
                    <CardDescription className="tabular-nums">
                        {event.number} ·{' '}
                        {event.starts_on === event.ends_on ? event.starts_on : `${event.starts_on} – ${event.ends_on}`}{' '}
                        · {payer.name}
                        {payer.phone ? ` (${payer.phone})` : ''}
                    </CardDescription>
                </CardHeader>
                {event.notes && (
                    <CardContent>
                        <p className="text-sm text-muted-foreground">{event.notes}</p>
                    </CardContent>
                )}
            </Card>
            <EventFolioCard
                folio={folio}
                einvoice={props.einvoice}
                businessDate={props.businessDate}
                chargeItems={props.chargeItems}
                paymentMethods={props.paymentMethods}
                paymentPurposes={props.paymentPurposes}
                can={can}
                urls={urls}
            />
            <Card>
                <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                    <div>
                        <CardTitle>Bookings</CardTitle>
                        <CardDescription>Activities and facilities booked on this event.</CardDescription>
                    </div>
                    {can.book && facilities.length > 0 && (
                        <Button
                            type="button"
                            size="sm"
                            onClick={() => {
                                setEditing(null);
                                setOpenBook(true);
                            }}
                        >
                            <Plus className="size-4" aria-hidden="true" />
                            Book
                        </Button>
                    )}
                </CardHeader>
                <CardContent>
                    <FacilityBookingsTable
                        rows={bookings}
                        currency={props.currency}
                        baseUrl={urls.base}
                        canBook={can.book}
                        canPost={can.postBooking}
                        emptyText="No bookings yet. Book an activity or facility for this event."
                        onEdit={(row) => {
                            setEditing(row);
                            setOpenBook(true);
                        }}
                    />
                </CardContent>
            </Card>
            <FacilityBookingDialog
                open={openBook}
                onOpenChange={setOpenBook}
                bookUrl={urls.book}
                quoteUrl={urls.quote}
                currency={props.currency}
                defaultDate={event.starts_on}
                facilities={facilities}
                eventId={event.id}
                editing={editing}
            />
        </AppLayout>
    );
}
