import { Form, Head, Link } from '@inertiajs/react';

import { bookingMoney } from '@/components/pms/booking/booking-api';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { GuestLayout } from '@/layouts/guest-layout';

export type WalkInSearch = {
    unit_type_id: number;
    nights: number;
    adults: number;
    day_use: boolean;
    start_time: string;
    hours: number;
};

export type WalkInOffer = { unitTypeId: number; name: string; total: string; version: string };

type Props = {
    property: string;
    currency: string;
    arrival: string;
    bookUrl: string;
    lobbyUrl: string;
    search: WalkInSearch;
    offers: WalkInOffer[] | null;
    dayUseAvailable: boolean;
    message?: string;
};

export default function WalkIn({
    property,
    currency,
    arrival,
    bookUrl,
    lobbyUrl,
    search,
    offers,
    dayUseAvailable,
    message,
}: Props) {
    const query = new URLSearchParams({ adults: String(search.adults), nights: String(search.nights) });
    if (search.day_use) {
        query.set('day_use', 'true');
        query.set('start_time', search.start_time);
        query.set('hours', String(search.hours));
    }
    return (
        <GuestLayout propertyName={property} subtitle="Walk-in booking">
            <Head title={`Walk-in booking · ${property}`} />
            <Link href={lobbyUrl} className={buttonVariants({ variant: 'outline' })}>
                Back to the property guide
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>Find a unit for {arrival}</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    {dayUseAvailable && (
                        <nav aria-label="Stay type" className="flex gap-2">
                            <Link
                                href={bookUrl}
                                aria-current={!search.day_use ? 'page' : undefined}
                                className={buttonVariants({ variant: search.day_use ? 'outline' : 'secondary' })}
                            >
                                Overnight
                            </Link>
                            <Link
                                href={bookUrl + '?day_use=true'}
                                aria-current={search.day_use ? 'page' : undefined}
                                className={buttonVariants({ variant: search.day_use ? 'secondary' : 'outline' })}
                            >
                                Day use
                            </Link>
                        </nav>
                    )}
                    <Form
                        key={String(search.day_use)}
                        action={bookUrl}
                        method="get"
                        className="grid gap-3 sm:grid-cols-3"
                    >
                        {({ processing }) => (
                            <>
                                <Label className="flex flex-col items-start gap-1">
                                    Adults
                                    <Input
                                        name="adults"
                                        type="number"
                                        min={1}
                                        max={8}
                                        defaultValue={search.adults}
                                        required
                                    />
                                </Label>
                                {search.day_use ? (
                                    <>
                                        <input type="hidden" name="day_use" value="true" />
                                        <Label className="flex flex-col items-start gap-1">
                                            Start time
                                            <Input
                                                name="start_time"
                                                type="time"
                                                step={1800}
                                                defaultValue={search.start_time}
                                                required
                                            />
                                        </Label>
                                        <Label className="flex flex-col items-start gap-1">
                                            Hours
                                            <Input
                                                name="hours"
                                                type="number"
                                                min={1}
                                                max={12}
                                                defaultValue={search.hours}
                                                required
                                            />
                                        </Label>
                                    </>
                                ) : (
                                    <Label className="flex flex-col items-start gap-1">
                                        Nights
                                        <Input
                                            name="nights"
                                            type="number"
                                            min={1}
                                            max={14}
                                            defaultValue={search.nights}
                                            required
                                        />
                                    </Label>
                                )}
                                <Button className="justify-self-start sm:col-span-3" loading={processing} type="submit">
                                    Search
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            {message && (
                <p role="alert" className="text-sm text-destructive">
                    {message}
                </p>
            )}
            {!message && !offers?.length && (
                <p className="text-sm text-muted-foreground">
                    No units are available. Change your search or contact the property.
                </p>
            )}
            {offers?.map((offer) => (
                <Card key={offer.unitTypeId}>
                    <CardHeader>
                        <CardTitle>{offer.name}</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-wrap items-center justify-between gap-3">
                        <p className="tabular-nums">{bookingMoney(currency, offer.total)}</p>
                        <Link
                            className={buttonVariants()}
                            href={`${bookUrl}/details?${query}&unit_type_id=${offer.unitTypeId}`}
                        >
                            Choose unit
                        </Link>
                    </CardContent>
                </Card>
            ))}
        </GuestLayout>
    );
}
