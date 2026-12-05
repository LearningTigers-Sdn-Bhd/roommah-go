import { Form, usePage } from '@inertiajs/react';

import { bookingMoney } from '@/components/pms/booking/booking-api';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { GuestLayout } from '@/layouts/guest-layout';

type Props = {
    units?: { unit_type: string; status: string }[];
    property: string;
    reference: string;
    arrive: string;
    depart: string;
    status: string;
    currency: string;
    cancellation: { fee: string; refund: string };
    cancelURL: string;
    reason: string;
};

export default function Manage({
    units = [],
    property,
    reference,
    arrive,
    depart,
    status,
    currency,
    cancellation,
    cancelURL,
    reason,
}: Props) {
    const message = usePage().flash.status;
    return (
        <GuestLayout propertyName={property} subtitle="Manage booking">
            <Card>
                <CardHeader>
                    <CardTitle>{reference}</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <p>
                        {status} · {arrive} to {depart}
                    </p>
                    {units.length > 1 && (
                        <ul className="grid gap-1 text-sm">
                            {units.map((unit, index) => (
                                <li key={index}>
                                    {unit.unit_type} · {unit.status}
                                </li>
                            ))}
                        </ul>
                    )}
                    {typeof message === 'string' && <p role="status">{message}</p>}
                    {reason && <p>{reason}</p>}
                    {cancelURL && (
                        <Form action={cancelURL} method="post" className="flex flex-col items-start gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="expected_refund" value={cancellation.refund} />
                                    <p>Cancellation fee {bookingMoney(currency, cancellation.fee)}</p>
                                    <p>Expected refund {bookingMoney(currency, cancellation.refund)}</p>
                                    {errors.expected_refund && <p role="alert">{errors.expected_refund}</p>}
                                    <Button variant="destructive" loading={processing} type="submit">
                                        Cancel this booking
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
