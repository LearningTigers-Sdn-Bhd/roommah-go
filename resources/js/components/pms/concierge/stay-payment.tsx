import { useState } from 'react';

import { loadCheckout, type CheckoutOrder } from '@/components/pms/booking/booking-api';
import { Button } from '@/components/ui/button';

export function StayPayment({
    url,
    propertyName,
    testPayment,
}: {
    url: string;
    propertyName: string;
    testPayment?: boolean;
}) {
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('');

    async function pay() {
        setBusy(true);
        setMessage('');
        try {
            const token =
                document.cookie
                    .split('; ')
                    .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
                    ?.slice('XSRF-TOKEN='.length) ?? '';
            const response = await fetch(url, {
                method: 'POST',
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(token) },
            });
            const order = (await response.json()) as CheckoutOrder & { message?: string };
            if (!response.ok) {
                setMessage(order.message || 'Checkout is unavailable. Reopen your stay link or contact your host.');
                return;
            }
            const Checkout = await loadCheckout();
            new Checkout({
                key: order.key_id,
                order_id: order.order_id,
                amount: order.amount_sen,
                currency: order.currency,
                name: propertyName,
                callback_url: order.callback_url,
                redirect: true,
                modal: { ondismiss: () => setBusy(false) },
            }).open();
            return;
        } catch {
            setMessage('Checkout could not open. Try again or ask your host how to pay.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <>
            {testPayment && (
                <p className="text-sm text-muted-foreground">This property is using Curlec test checkout.</p>
            )}
            <Button type="button" loading={busy} onClick={() => void pay()}>
                Pay with Curlec
            </Button>
            {message && (
                <p role="alert" className="text-sm text-destructive">
                    {message}
                </p>
            )}
        </>
    );
}
