import { Form, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';

import { BookingFormErrors } from './staff-fields';

export type Client = { last_used_at: string | null };

export function BookingPublication({
    base,
    site,
    paymentMode,
    published,
    hosted,
    canPublish,
    canSwitchPayments,
}: {
    base: string;
    site: string;
    paymentMode: 'test' | 'live';
    published: boolean;
    hosted: boolean;
    canPublish: boolean;
    canSwitchPayments: boolean;
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Publication and payments</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <p>
                    {published ? 'Published' : 'Unpublished'} ·{' '}
                    {paymentMode === 'test' ? 'Test payments' : 'Live payments'}
                </p>
                {hosted && published && (
                    <a className="text-sm underline" href={site}>
                        View booking website
                    </a>
                )}
                {canPublish && (
                    <Form
                        action={`${base}/publication`}
                        method="put"
                        className="flex flex-col items-start gap-3"
                        transform={(data) => ({ published: !published, confirm_test: data.confirm_test === 'on' })}
                    >
                        {({ errors, processing }) => (
                            <>
                                {!published && paymentMode === 'test' && (
                                    <Label className="flex items-center gap-2">
                                        <input name="confirm_test" type="checkbox" /> Publish with test payments
                                    </Label>
                                )}
                                <BookingFormErrors errors={errors} />
                                <Button type="submit" loading={processing}>
                                    {published ? 'Unpublish' : 'Publish'}
                                </Button>
                            </>
                        )}
                    </Form>
                )}
                {canSwitchPayments && (
                    <Form
                        action={`${base}/payment-mode`}
                        method="put"
                        transform={() => ({ payment_mode: paymentMode === 'test' ? 'live' : 'test' })}
                    >
                        {({ errors, processing }) => (
                            <>
                                <BookingFormErrors errors={errors} />
                                <Button type="submit" variant="outline" loading={processing}>
                                    Switch to {paymentMode === 'test' ? 'live' : 'test'} payments
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}

export function BookingClientSettings({
    base,
    client,
    origins,
}: {
    base: string;
    client: Client | null;
    origins: string[] | null;
}) {
    const token = usePage().flash.bookingToken;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Booking API client</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                {typeof token === 'string' && (
                    <div role="status" className="flex flex-col gap-2 rounded-lg border p-3">
                        <p>Copy this token now. It is shown once.</p>
                        <code className="break-all text-sm">{token}</code>
                    </div>
                )}
                {client && (
                    <p className="text-sm">
                        {client.last_used_at
                            ? `Last used ${new Date(client.last_used_at).toLocaleString()}`
                            : 'Token has never been used'}
                    </p>
                )}
                <Form action={`${base}/client`} method="post" className="grid gap-3">
                    {({ errors, processing }) => (
                        <>
                            <Label htmlFor="booking-origins">Allowed HTTPS origins, one per line</Label>
                            <textarea
                                id="booking-origins"
                                name="origins"
                                rows={3}
                                defaultValue={origins?.join('\n')}
                                className="rounded-lg border bg-background p-2 text-sm"
                            />
                            <BookingFormErrors errors={errors} />
                            <div>
                                <Button type="submit" loading={processing}>
                                    {client ? 'Replace API token' : 'Create API token'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
                {client && (
                    <Form action={`${base}/client`} method="delete">
                        {({ processing }) => (
                            <Button type="submit" variant="outline" loading={processing}>
                                Revoke API token
                            </Button>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
