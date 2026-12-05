import { Button } from '@/components/ui/button';
import { GuestLayout } from '@/layouts/guest-layout';

export default function PaymentReturn({ property, expired }: { property: string; expired: boolean }) {
    return (
        <GuestLayout propertyName={property} subtitle="Payment">
            <h1 className="text-2xl font-semibold">Verifying your payment</h1>
            <p>
                {expired
                    ? 'Your hold ended while payment was processing. Check your email for confirmation or contact the property.'
                    : 'We’re waiting for Curlec to verify your payment. We’ll email your booking confirmation once it clears.'}
            </p>
            <div>
                <Button onClick={() => window.location.reload()}>Check payment status</Button>
            </div>
        </GuestLayout>
    );
}
