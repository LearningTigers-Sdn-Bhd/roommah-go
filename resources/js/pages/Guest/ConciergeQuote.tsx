import { Head, Link } from '@inertiajs/react';

import { BookingCheckout } from '@/components/pms/booking/checkout';
import { bookingMoney, type Hold, type Offer, type Search } from '@/components/pms/booking/booking-api';
import { buttonVariants } from '@/components/ui/button';
import { GuestLayout } from '@/layouts/guest-layout';

type Props = Search & {
    property: string;
    lobby: string;
    api?: string;
    message?: string;
    testMode?: boolean;
    quote?: Offer;
    quotedTotal?: string;
    checkout?: Hold & { token: string };
};

export default function ConciergeQuote({
    property,
    lobby,
    api,
    message,
    quote,
    quotedTotal,
    checkout,
    testMode,
    ...search
}: Props) {
    return (
        <GuestLayout propertyName={property} subtitle="Your quote">
            <Head title={`Your quote · ${property}`} />
            {message && <p role="alert">{message}</p>}
            {testMode && (
                <p className="text-sm text-muted-foreground">
                    Test checkout. A test payment does not confirm a live booking.
                </p>
            )}
            {api && quote && (
                <>
                    <p className="text-sm tabular-nums">
                        {search.arrival} to {search.departure} · {search.adults} adult(s) · {search.children} child(ren)
                    </p>
                    {quotedTotal && quotedTotal !== quote.total && (
                        <p role="status" className="text-sm">
                            The price has changed from {bookingMoney(quote.currency, quotedTotal)}. Review the current
                            total below.
                        </p>
                    )}
                    <BookingCheckout
                        api={api}
                        property={property}
                        search={search}
                        initialOffer={quote}
                        selections={[]}
                        initialHold={checkout}
                        close={() => window.location.assign(lobby)}
                    />
                </>
            )}
            <Link href={lobby} className={buttonVariants({ variant: 'outline' })}>
                Back to the property guide
            </Link>
        </GuestLayout>
    );
}
