import { GuestLayout } from '@/layouts/guest-layout';

export default function Unavailable() {
    return (
        <GuestLayout subtitle="Online booking">
            <h1 className="text-2xl font-semibold">Online booking is unavailable</h1>
            <p>This property is not taking online bookings. Contact the property directly.</p>
        </GuestLayout>
    );
}
