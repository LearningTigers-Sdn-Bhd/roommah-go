import { Form, Link } from '@inertiajs/react';

import { BookingTable, type BookingRow } from '@/components/pms/company-portal/portal-tables';
import { Button, buttonVariants } from '@/components/ui/button';
import { PortalLayout } from '@/layouts/portal-layout';

type Property = {
    link_id: number;
    code: string;
    name: string;
    company: string;
    currency: string;
    balance: string;
    arrivals: number;
    live: boolean;
    unavailable: string;
};

export default function Landing({
    properties,
    invitations = [],
    arrivals = [],
    recent = [],
    all,
}: {
    properties: Property[];
    invitations?: Property[];
    arrivals?: BookingRow[];
    recent?: BookingRow[];
    all?: boolean;
}) {
    return (
        <PortalLayout title={all ? 'Properties' : 'Company dashboard'}>
            {invitations.length > 0 && (
                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">Invitations</h2>
                    {invitations.map((p) => (
                        <div
                            className="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-card p-4"
                            key={p.link_id}
                        >
                            <div>
                                <p className="font-medium">{p.name}</p>
                                <p className="text-sm text-muted-foreground">{p.company}</p>
                            </div>
                            <div className="flex items-center gap-2">
                                <Form action={`/portal/links/${p.link_id}/decline`} method="post">
                                    {({ processing }) => (
                                        <Button type="submit" variant="outline" loading={processing}>
                                            Decline
                                        </Button>
                                    )}
                                </Form>
                                <Form action={`/portal/links/${p.link_id}/accept`} method="post">
                                    {({ processing, errors }) => (
                                        <>
                                            <Button type="submit" loading={processing}>
                                                Accept
                                            </Button>
                                            {errors.link && (
                                                <p role="alert" className="text-sm text-destructive">
                                                    {errors.link}
                                                </p>
                                            )}
                                        </>
                                    )}
                                </Form>
                            </div>
                        </div>
                    ))}
                </section>
            )}
            {!all && (
                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">Upcoming arrivals</h2>
                    <BookingTable bookings={arrivals} />
                </section>
            )}
            <section className="flex flex-col gap-3">
                {!all && (
                    <div className="flex items-center justify-between gap-2">
                        <h2 className="text-lg font-semibold">Properties</h2>
                        <Link href="/portal/properties" className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
                            View all
                        </Link>
                    </div>
                )}
                {properties.length === 0 && <p className="text-sm text-muted-foreground">No linked properties yet.</p>}
                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {properties.map((p) => (
                        <article
                            key={p.link_id}
                            className="flex flex-col items-start gap-2 rounded-lg border bg-card p-4"
                        >
                            <h3 className="font-medium">{p.name}</h3>
                            <p className="text-sm text-muted-foreground">{p.company}</p>
                            {p.live ? (
                                <>
                                    <p className="text-sm tabular-nums">
                                        {p.currency} {p.balance} open balance
                                    </p>
                                    <p className="text-sm">{p.arrivals} arrivals in the next 7 days</p>
                                    <Link href={`/portal/${p.code}`} className={buttonVariants({ size: 'sm' })}>
                                        Open {p.name}
                                    </Link>
                                </>
                            ) : (
                                <p className="text-sm text-muted-foreground">{p.unavailable}</p>
                            )}
                        </article>
                    ))}
                </div>
            </section>
            {!all && (
                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">Recent bookings</h2>
                    <BookingTable bookings={recent} />
                </section>
            )}
        </PortalLayout>
    );
}
