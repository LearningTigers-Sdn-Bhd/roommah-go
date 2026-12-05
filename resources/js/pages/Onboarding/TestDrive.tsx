import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Sample = {
    property: string;
    unit: string;
    guest: string;
    reference: string;
    arrival: string;
    departure: string;
    checkIn: string;
    checkOut: string;
    nights: number;
    currency: string;
    nightly: string;
    accommodation: string;
    cleaning: string;
    deposit: string;
    balance: string;
};

const steps = ['Booking', 'Folio', 'Guest arrival'] as const;

export default function TestDrive({ setupUrl, sample }: { setupUrl: string; sample: Sample }) {
    const [current, setCurrent] = useState(0);
    const step = steps[current];

    return (
        <AppLayout
            title="Test drive"
            actions={
                <Link href={setupUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to setup
                </Link>
            }
        >
            <Head title="Property setup test drive" />
            <p className="text-sm text-muted-foreground">
                Walk through a sample booking at {sample.property}. You can try each step without creating bookings,
                posting payments or contacting guests.
            </p>
            <nav aria-label="Test drive steps" className="flex flex-wrap gap-2">
                {steps.map((label, index) => (
                    <Button
                        key={label}
                        type="button"
                        aria-current={index === current ? 'step' : undefined}
                        variant={index === current ? 'secondary' : 'ghost'}
                        onClick={() => setCurrent(index)}
                    >
                        {label}
                    </Button>
                ))}
            </nav>
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>{step}</CardTitle>
                    <CardDescription>Sample stay {sample.reference}</CardDescription>
                </CardHeader>
                <CardContent>
                    {step === 'Booking' && (
                        <dl className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <dt className="text-sm text-muted-foreground">Guest</dt>
                                <dd>{sample.guest}</dd>
                            </div>
                            <div>
                                <dt className="text-sm text-muted-foreground">Unit</dt>
                                <dd>{sample.unit}</dd>
                            </div>
                            <div>
                                <dt className="text-sm text-muted-foreground">Dates</dt>
                                <dd>
                                    {sample.arrival} to {sample.departure} · {sample.nights} nights
                                </dd>
                            </div>
                            <div>
                                <dt className="text-sm text-muted-foreground">Nightly rate</dt>
                                <dd className="tabular-nums">
                                    {sample.currency} {sample.nightly}
                                </dd>
                            </div>
                        </dl>
                    )}
                    {step === 'Folio' && (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Entry</TableHead>
                                    <TableHead className="text-right">Amount ({sample.currency})</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                <TableRow>
                                    <TableCell>Accommodation</TableCell>
                                    <TableCell className="text-right tabular-nums">{sample.accommodation}</TableCell>
                                </TableRow>
                                <TableRow>
                                    <TableCell>Cleaning fee</TableCell>
                                    <TableCell className="text-right tabular-nums">{sample.cleaning}</TableCell>
                                </TableRow>
                                <TableRow>
                                    <TableCell>Advance payment</TableCell>
                                    <TableCell className="text-right tabular-nums">−{sample.deposit}</TableCell>
                                </TableRow>
                            </TableBody>
                            <TableFooter>
                                <TableRow>
                                    <TableCell>Balance due</TableCell>
                                    <TableCell className="text-right tabular-nums">{sample.balance}</TableCell>
                                </TableRow>
                            </TableFooter>
                        </Table>
                    )}
                    {step === 'Guest arrival' && (
                        <div className="flex flex-col gap-4">
                            <p>
                                Welcome to {sample.property}, {sample.guest}. Your stay is in {sample.unit}.
                            </p>
                            <dl className="grid gap-4 sm:grid-cols-2">
                                <div>
                                    <dt className="text-sm text-muted-foreground">Check-in</dt>
                                    <dd>
                                        {sample.arrival} from {sample.checkIn}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">Check-out</dt>
                                    <dd>
                                        {sample.departure} by {sample.checkOut}
                                    </dd>
                                </div>
                            </dl>
                            <p className="text-sm text-muted-foreground">
                                Guests use their stay link to review the house rules and complete online pre-check-in.
                            </p>
                        </div>
                    )}
                </CardContent>
                <CardFooter className="flex justify-between gap-2">
                    <Button
                        type="button"
                        variant="outline"
                        disabled={current === 0}
                        onClick={() => setCurrent(current - 1)}
                    >
                        Previous
                    </Button>
                    {current === steps.length - 1 ? (
                        <Link href={setupUrl} className={buttonVariants()}>
                            Return to setup
                        </Link>
                    ) : (
                        <Button type="button" onClick={() => setCurrent(current + 1)}>
                            Next
                        </Button>
                    )}
                </CardFooter>
            </Card>
        </AppLayout>
    );
}
