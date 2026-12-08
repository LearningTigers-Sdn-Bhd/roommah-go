import { Link } from '@inertiajs/react';

import { BookingTable, PortalPagination, type BookingRow } from '@/components/pms/company-portal/portal-tables';
import { buttonVariants } from '@/components/ui/button';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';

export default function Bookings({
    bookings,
    canBook,
    page,
    next,
}: {
    bookings: BookingRow[];
    canBook: boolean;
    page: number;
    next: boolean;
}) {
    const { base } = usePortalProperty();
    return (
        <PortalLayout
            title="Bookings"
            actions={
                canBook && (
                    <Link href={base + '/bookings/new'} className={buttonVariants()}>
                        Book a stay
                    </Link>
                )
            }
        >
            <BookingTable bookings={bookings} />
            <PortalPagination base={base + '/bookings'} page={page} next={next} />
        </PortalLayout>
    );
}
