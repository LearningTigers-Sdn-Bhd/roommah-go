import { useRef, useState, type FormEvent } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { BookingTerms } from './booking-terms';

import {
    bookingMoney,
    bookingRequest,
    BookingError,
    loadCheckout,
    type CheckoutOrder,
    type BookingSelection,
    type Hold,
    type Offer,
    type Search,
} from './booking-api';

type Props = {
    api: string;
    property: string;
    search: Search;
    initialOffer: Offer;
    selections: BookingSelection[];
    close: () => void;
    initialHold?: Hold & { token: string };
};

export function BookingCheckout({ api, property, search, initialOffer, selections, close, initialHold }: Props) {
    const [offer, setOffer] = useState(initialOffer);
    const [token, setToken] = useState(initialHold?.token ?? '');
    const [expiry, setExpiry] = useState(initialHold?.hold.expires_at ?? '');
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('');
    const [confirmation, setConfirmation] = useState<Hold>();
    const [waiting, setWaiting] = useState(initialHold?.hold.status === 'expired');
    const holdRequest = useRef<{ body: string; key: string } | undefined>(undefined);
    const holdURL = `${api}/holds/${token}`;
    const free = /^0(?:\.0+)?$/.test(offer.total);

    async function run(action: () => Promise<void>) {
        setBusy(true);
        setMessage('');
        try {
            await action();
        } catch (error) {
            if (error instanceof BookingError && error.quote) setOffer(error.quote);
            setMessage(error instanceof Error ? error.message : 'Please try again.');
        } finally {
            setBusy(false);
        }
    }

    function reserve(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const request = {
            ...search,
            lines: selections,
            quote_version: offer.quote_version,
            guest: Object.fromEntries(fields),
        };
        const body = JSON.stringify(request);
        if (holdRequest.current?.body !== body) {
            holdRequest.current = { body, key: crypto.randomUUID() };
        }
        const key = holdRequest.current.key;
        void run(async () => {
            const result = await bookingRequest<Hold & { token: string }>(`${api}/holds`, 'POST', request, key);
            setToken(result.token);
            setExpiry(result.hold.expires_at);
        });
    }

    async function checkStatus() {
        const result = await bookingRequest<Hold>(holdURL);
        if (result.hold.status === 'confirmed') {
            setConfirmation(result);
            setWaiting(false);
            return;
        }
        setMessage(
            result.hold.status === 'expired'
                ? 'Your hold ended. If Curlec charged you, check your email for confirmation or contact the property.'
                : 'We’re waiting for Curlec to verify your payment. Check again in a moment.',
        );
    }

    function pay() {
        void run(async () => {
            if (free) {
                const result = await bookingRequest<Hold>(`${holdURL}/confirm`, 'POST', {
                    quote_version: offer.quote_version,
                });
                setConfirmation(result);
                return;
            }
            const order = await bookingRequest<CheckoutOrder>(`${holdURL}/payment`, 'POST', {
                quote_version: offer.quote_version,
            });
            const Checkout = await loadCheckout();
            const modal = { ondismiss: () => setWaiting(true) };
            const payment = new Checkout({
                key: order.key_id,
                order_id: order.order_id,
                amount: order.amount_sen,
                currency: order.currency,
                name: property,
                modal,
                ...(order.callback_url
                    ? { callback_url: order.callback_url, redirect: true }
                    : {
                          handler: () => {
                              setWaiting(true);
                              void run(checkStatus);
                          },
                      }),
            });
            payment.open();
        });
    }

    function release() {
        if (!token) {
            close();
            return;
        }
        void run(async () => {
            await bookingRequest(holdURL, 'DELETE');
            close();
        });
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>
                    {confirmation
                        ? 'Booking confirmed'
                        : selections.length > 1
                          ? `${selections.length} units`
                          : offer.unit_type}
                </CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                {confirmation?.manage_url ? (
                    <a href={confirmation.manage_url} className={buttonVariants()}>
                        Manage your booking
                    </a>
                ) : confirmation ? (
                    <p role="status">{confirmation.message}</p>
                ) : (
                    <>
                        <dl className="grid gap-2 text-sm tabular-nums">
                            <div className="flex justify-between gap-3">
                                <dt>Stay total</dt>
                                <dd>{bookingMoney(offer.currency, offer.total)}</dd>
                            </div>
                            {offer.security_deposit && (
                                <div className="flex justify-between gap-3">
                                    <dt>Security deposit</dt>
                                    <dd>{bookingMoney(offer.currency, offer.security_deposit)}</dd>
                                </div>
                            )}
                            <div className="flex justify-between gap-3 font-medium">
                                <dt>Pay now</dt>
                                <dd>{bookingMoney(offer.currency, offer.due_now)}</dd>
                            </div>
                            {!/^0(?:\.0+)?$/.test(offer.tax_at_property) && (
                                <div className="flex justify-between gap-3">
                                    <dt>Taxes at the property</dt>
                                    <dd>{bookingMoney(offer.currency, offer.tax_at_property)}</dd>
                                </div>
                            )}
                        </dl>
                        {offer.lines && (
                            <ul className="grid gap-1 text-sm">
                                {offer.lines.map((line, index) => (
                                    <li key={index} className="flex justify-between gap-3">
                                        <span>
                                            {line.unit_type} · {line.rate_plan}
                                        </span>
                                        <span className="tabular-nums">{bookingMoney(line.currency, line.total)}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <BookingTerms offer={offer} />
                        {message && (
                            <p role="status" className="text-sm">
                                {message}
                            </p>
                        )}
                        {token ? (
                            <div className="flex flex-col gap-3">
                                <p className="text-sm text-muted-foreground">
                                    Hold ends at{' '}
                                    {new Date(expiry).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}.
                                </p>
                                <div className="flex flex-wrap gap-2">
                                    <Button
                                        loading={busy}
                                        onClick={pay}
                                        disabled={initialHold?.hold.status === 'expired'}
                                    >
                                        {free ? 'Confirm booking' : 'Continue to Curlec'}
                                    </Button>
                                    {waiting && (
                                        <Button variant="outline" onClick={() => void run(checkStatus)} disabled={busy}>
                                            Check payment status
                                        </Button>
                                    )}
                                    <Button variant="ghost" onClick={release} disabled={busy}>
                                        Release hold
                                    </Button>
                                </div>
                            </div>
                        ) : (
                            <form onSubmit={reserve} className="grid gap-3">
                                <GuestFields />
                                <div className="flex flex-wrap gap-2">
                                    <Button type="submit" loading={busy}>
                                        {selections.length > 1 ? 'Hold these units' : 'Hold this unit'}
                                    </Button>
                                    <Button type="button" variant="ghost" disabled={busy} onClick={release}>
                                        Back to offers
                                    </Button>
                                </div>
                            </form>
                        )}
                    </>
                )}
            </CardContent>
        </Card>
    );
}

function GuestFields() {
    return (
        <>
            <div className="grid gap-3 sm:grid-cols-2">
                <div className="grid gap-1">
                    <Label htmlFor="booking-name">Full name</Label>
                    <Input id="booking-name" name="name" autoComplete="name" maxLength={150} required />
                </div>
                <div className="grid gap-1">
                    <Label htmlFor="booking-email">Email</Label>
                    <Input id="booking-email" name="email" type="email" autoComplete="email" maxLength={254} required />
                </div>
                <div className="grid gap-1">
                    <Label htmlFor="booking-phone">Phone number</Label>
                    <Input id="booking-phone" name="phone" type="tel" autoComplete="tel" maxLength={40} required />
                </div>
                <div className="grid gap-1">
                    <Label htmlFor="booking-nationality">Nationality code</Label>
                    <Input
                        id="booking-nationality"
                        name="nationality"
                        placeholder="MY"
                        pattern="[A-Za-z]{2}"
                        maxLength={2}
                        required
                    />
                </div>
            </div>
            <div className="grid gap-1">
                <Label htmlFor="booking-requests">Special requests</Label>
                <Input id="booking-requests" name="special_requests" maxLength={1000} />
            </div>
        </>
    );
}
