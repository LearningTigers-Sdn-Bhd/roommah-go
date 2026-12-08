import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { BookingLineForm, type BookingLine, type Plan } from '@/components/pms/company-portal/booking-line';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';
import type { EnumOption } from '@/types/pms';

type CartLine = { line: BookingLine; name: string; total: string };

function cents(value: string) {
    const [whole, fraction = ''] = value.split('.');
    return BigInt(whole) * 100n + BigInt(fraction.padEnd(2, '0'));
}

export default function Book({
    plans,
    today,
    identityTypes,
}: {
    plans: Plan[];
    today: string;
    identityTypes: EnumOption[];
}) {
    const { base, currency } = usePortalProperty();
    const [arrival, setArrival] = useState('');
    const [departure, setDeparture] = useState('');
    const [cart, setCart] = useState<CartLine[]>([]);
    const [name, setName] = useState('');
    const [reference, setReference] = useState('');
    const form = useForm({
        arrival_date: '',
        departure_date: '',
        external_reference: '',
        name: '',
        expected_total: '',
        lines: [] as BookingLine[],
    });
    const total = cart.reduce((sum, row) => sum + cents(row.total), 0n);
    const expected = `${total / 100n}.${(total % 100n).toString().padStart(2, '0')}`;

    function book() {
        form.transform(() => ({
            arrival_date: arrival,
            departure_date: departure,
            external_reference: reference,
            name,
            expected_total: expected,
            lines: cart.map((row) => row.line),
        }));
        form.post(base + '/bookings');
    }

    return (
        <PortalLayout
            title="Book a stay"
            actions={
                <Link href={base + '/bookings'} className={buttonVariants({ variant: 'outline' })}>
                    Back to bookings
                </Link>
            }
        >
            {plans.length === 0 ? (
                <p className="text-muted-foreground">
                    No rates are available for your company. Contact the property to make a booking.
                </p>
            ) : (
                <>
                    <div className="grid gap-3 sm:grid-cols-3">
                        <label className="flex flex-col gap-1 text-sm">
                            Arrival
                            <Input
                                type="date"
                                min={today}
                                value={arrival}
                                onChange={(e) => {
                                    setArrival(e.target.value);
                                    setCart([]);
                                }}
                            />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Departure
                            <Input
                                type="date"
                                min={arrival || today}
                                value={departure}
                                onChange={(e) => {
                                    setDeparture(e.target.value);
                                    setCart([]);
                                }}
                            />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Group name
                            <Input maxLength={200} value={name} onChange={(e) => setName(e.target.value)} />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Your booking reference
                            <Input maxLength={255} value={reference} onChange={(e) => setReference(e.target.value)} />
                        </label>
                    </div>
                    {cart.length < 20 && cart.reduce((sum, row) => sum + row.line.rooms, 0) < 99 && (
                        <BookingLineForm
                            key={`${arrival}/${departure}/${cart.length}`}
                            base={base}
                            currency={currency}
                            plans={plans}
                            identityTypes={identityTypes}
                            arrival={arrival}
                            departure={departure}
                            previous={cart.map((row) => row.line)}
                            onAdd={(line, offer) => setCart([...cart, { line, name: offer.name, total: offer.total }])}
                        />
                    )}
                    {cart.length > 0 && (
                        <section className="flex flex-col gap-3 rounded-lg border bg-card p-4">
                            <h2 className="font-semibold">Booking summary</h2>
                            {cart.map((row, i) => (
                                <div key={i} className="flex items-center justify-between gap-3 border-b py-2 text-sm">
                                    <span>
                                        {row.line.rooms} × {row.name}
                                    </span>
                                    <span className="tabular-nums">
                                        {currency} {row.total}
                                    </span>
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => setCart(cart.filter((_, index) => i !== index))}
                                    >
                                        Remove
                                    </Button>
                                </div>
                            ))}
                            <p className="font-semibold tabular-nums">
                                Booking total {currency} {expected}
                            </p>
                            {Object.values(form.errors).map((message) => (
                                <p key={message} role="alert" className="text-sm text-destructive">
                                    {message}
                                </p>
                            ))}
                            <Button className="self-start" loading={form.processing} onClick={book}>
                                Confirm booking
                            </Button>
                        </section>
                    )}
                </>
            )}
        </PortalLayout>
    );
}
