import { Form, Head, Link } from '@inertiajs/react';

import { bookingMoney } from '@/components/pms/booking/booking-api';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { GuestLayout } from '@/layouts/guest-layout';

import type { WalkInOffer, WalkInSearch } from './WalkIn';

type Props = {
    property: string;
    currency: string;
    arrival: string;
    bookUrl: string;
    searchUrl: string;
    search: WalkInSearch;
    offer: WalkInOffer;
    bookingKey: string;
};

const contactFields = [
    { name: 'name', label: 'Full name', max: 200, autoComplete: 'name' },
    { name: 'email', label: 'Email', type: 'email', max: 255, autoComplete: 'email' },
    { name: 'phone', label: 'Phone', type: 'tel', max: 40, autoComplete: 'tel' },
    { name: 'nationality', label: 'Two-letter nationality code (e.g. MY)', max: 2, autoComplete: 'off' },
];

export default function WalkInDetails({
    property,
    currency,
    arrival,
    bookUrl,
    searchUrl,
    search,
    offer,
    bookingKey,
}: Props) {
    return (
        <GuestLayout propertyName={property} subtitle="Your walk-in booking">
            <Head title={`Your walk-in booking · ${property}`} />
            <Link href={searchUrl} className={buttonVariants({ variant: 'outline' })}>
                Back to available units
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>{offer.name}</CardTitle>
                    <CardDescription className="tabular-nums">
                        {arrival} ·{' '}
                        {search.day_use ? `${search.start_time} for ${search.hours}h` : `${search.nights} night(s)`}
                        {' · '}
                        {bookingMoney(currency, offer.total)}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={bookUrl}
                        method="post"
                        transform={(data) => ({
                            ...data,
                            search,
                            key: bookingKey,
                            version: offer.version,
                        })}
                        className="flex flex-col gap-4"
                    >
                        {({ processing, errors }) => (
                            <>
                                {contactFields.map((field) => (
                                    <div key={field.name} className="flex flex-col gap-1">
                                        <Label htmlFor={field.name}>{field.label}</Label>
                                        <Input
                                            id={field.name}
                                            name={field.name}
                                            type={field.type}
                                            autoComplete={field.autoComplete}
                                            maxLength={field.max}
                                            required
                                        />
                                        {errors[field.name] && (
                                            <p className="text-sm text-destructive">{errors[field.name]}</p>
                                        )}
                                    </div>
                                ))}
                                {errors.booking && (
                                    <p role="alert" className="text-sm text-destructive">
                                        {errors.booking}
                                    </p>
                                )}
                                <Button type="submit" className="self-start" loading={processing}>
                                    Book and continue to check-in
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
