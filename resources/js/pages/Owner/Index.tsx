import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { OwnerLayout } from '@/layouts/owner-layout';

type Props = {
    properties: { code: string; name: string; unitCount: number; nightsBookedThisMonth: number }[];
    invitations: { linkId: number; propertyName: string; unitOwnerName: string }[];
};

export default function OwnerIndex({ properties, invitations }: Props) {
    return (
        <OwnerLayout title="Your properties">
            <Head title="Owner portal" />

            {invitations.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Pending invitations</CardTitle>
                        <CardDescription>Accept a property link to view your units and statements.</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3">
                        {invitations.map((inv) => (
                            <div
                                key={inv.linkId}
                                className="flex flex-wrap items-center justify-between gap-4 rounded-lg border px-4 py-3"
                            >
                                <div>
                                    <p className="font-medium">{inv.propertyName}</p>
                                    <p className="text-sm text-muted-foreground">As {inv.unitOwnerName}</p>
                                </div>
                                <div className="flex items-center gap-2">
                                    <Form action={`/owner/links/${inv.linkId}/accept`} method="post">
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" loading={processing}>
                                                Accept
                                            </Button>
                                        )}
                                    </Form>
                                    <Form action={`/owner/links/${inv.linkId}/decline`} method="post">
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="outline" loading={processing}>
                                                Decline
                                            </Button>
                                        )}
                                    </Form>
                                </div>
                            </div>
                        ))}
                    </CardContent>
                </Card>
            )}

            {properties.length === 0 ? (
                <Card>
                    <CardContent className="py-8 text-sm text-muted-foreground">
                        No linked properties yet. Your operator will invite you when your units are ready.
                    </CardContent>
                </Card>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {properties.map((p) => (
                        <Card key={p.code}>
                            <CardHeader>
                                <CardTitle>{p.name}</CardTitle>
                                <CardDescription className="tabular-nums">
                                    {p.unitCount} active {p.unitCount === 1 ? 'unit' : 'units'} ·{' '}
                                    {p.nightsBookedThisMonth} booked nights this month
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Link href={`/owner/${p.code}`} className={buttonVariants({ size: 'sm' })}>
                                    Open portal
                                </Link>
                            </CardContent>
                        </Card>
                    ))}
                </div>
            )}
        </OwnerLayout>
    );
}
