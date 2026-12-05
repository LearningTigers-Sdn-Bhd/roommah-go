import { Head } from '@inertiajs/react';

import { BookingClientSettings, type Client } from '@/components/pms/booking/staff-publication';
import { AppLayout } from '@/layouts/app-layout';

type Props = { base: string; enabled: boolean; client: Client | null; origins: string[] | null };

export default function BookingClient({ base, enabled, client, origins }: Props) {
    return (
        <AppLayout title="Booking API">
            <Head title="Booking API client" />
            <div className="grid max-w-3xl gap-5">
                {enabled ? (
                    <BookingClientSettings base={base} client={client} origins={origins} />
                ) : (
                    <p>Ask your administrator to enable API-only mode before creating a booking token.</p>
                )}
            </div>
        </AppLayout>
    );
}
