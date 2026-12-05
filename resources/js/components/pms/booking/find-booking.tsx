import { useState, type FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import { bookingRequest } from './booking-api';

export function FindBooking({ api }: { api: string }) {
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    async function find(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const fields = Object.fromEntries(new FormData(event.currentTarget));
        setBusy(true);
        setError('');
        try {
            const booking = await bookingRequest<{ manage_url: string }>(`${api}/bookings/find`, 'POST', fields);
            window.location.assign(booking.manage_url);
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Please try again.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Find your booking</CardTitle>
            </CardHeader>
            <CardContent>
                <form className="grid gap-4 sm:grid-cols-3 sm:items-end" onSubmit={(event) => void find(event)}>
                    <div className="grid gap-1">
                        <Label htmlFor="lookup-code">Booking code</Label>
                        <Input id="lookup-code" name="short_code" maxLength={12} required />
                    </div>
                    <div className="grid gap-1">
                        <Label htmlFor="lookup-email">Booking email</Label>
                        <Input id="lookup-email" name="email" type="email" autoComplete="email" required />
                    </div>
                    <Button type="submit" loading={busy}>
                        Find booking
                    </Button>
                    {error && (
                        <p className="text-sm sm:col-span-3" role="alert">
                            {error}
                        </p>
                    )}
                </form>
            </CardContent>
        </Card>
    );
}
