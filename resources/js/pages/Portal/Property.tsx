import { Link } from '@inertiajs/react';

import {
    BookingTable,
    InvoiceTable,
    PortalStats,
    type BalanceSummary,
    type BookingRow,
    type InvoiceRow,
} from '@/components/pms/company-portal/portal-tables';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';

export default function Property({
    company,
    status,
    canBook,
    cutoff,
    arrivals,
    arrivalsCount,
    recent,
    invoices,
    credit,
    summary,
}: {
    company: string;
    status: string;
    canBook: boolean;
    cutoff: number | null;
    arrivals: BookingRow[];
    arrivalsCount: number;
    recent: BookingRow[];
    invoices: InvoiceRow[];
    credit: { headroom: string | null };
    summary: BalanceSummary;
}) {
    const { base, property, currency } = usePortalProperty();
    return (
        <PortalLayout
            title={property?.name ?? company}
            actions={
                canBook && (
                    <Link className={buttonVariants()} href={base + '/bookings/new'}>
                        Book a stay
                    </Link>
                )
            }
        >
            <div className="flex flex-wrap items-center gap-3">
                <span className="font-medium">{company}</span>
                <Badge variant="outline">{status}</Badge>
                <span className="text-sm text-muted-foreground">
                    {cutoff === null
                        ? 'Cancellations by request only'
                        : `Free cancellation until ${cutoff} days before arrival`}
                </span>
            </div>
            {!canBook && (
                <p className="rounded-lg border bg-card p-3 text-sm">
                    Your company can’t book at this property right now. Contact the property.
                </p>
            )}
            <PortalStats
                items={[
                    ['Open balance', `${currency} ${summary.balance}`],
                    ['Overdue', `${currency} ${summary.overdue}`],
                    ['Arrivals, 7 days', arrivalsCount],
                    ['Credit available', credit.headroom === null ? 'No limit' : `${currency} ${credit.headroom}`],
                ]}
            />
            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-semibold">Upcoming arrivals</h2>
                <BookingTable bookings={arrivals} />
            </section>
            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-semibold">Open invoices</h2>
                <InvoiceTable invoices={invoices} base={base} currency={currency} />
            </section>
            <section className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-semibold">Recent bookings</h2>
                    <Link href={base + '/bookings'} className="text-sm text-primary hover:underline">
                        View all
                    </Link>
                </div>
                <BookingTable bookings={recent} />
            </section>
        </PortalLayout>
    );
}
