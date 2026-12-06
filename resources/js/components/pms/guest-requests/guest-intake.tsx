import { Form, usePage } from '@inertiajs/react';

import { type Choice, RequestDetails, RequestErrors, RequestSelect } from '@/components/pms/guest-requests/fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export function GuestRequestIntake({ url, types }: { url: string; types: Choice[] }) {
    const sent = usePage().flash?.guestRequestSent;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Request help</CardTitle>
            </CardHeader>
            <CardContent>
                <Form method="post" action={url} resetOnSuccess={['details']} className="grid gap-3">
                    {({ processing, errors }) => (
                        <>
                            <RequestSelect label="Request type" name="type" options={types} value={types[0]?.value} />
                            <RequestDetails />
                            <RequestErrors errors={errors} />
                            {typeof sent === 'string' && (
                                <p role="status" className="text-sm text-success">
                                    {sent}
                                </p>
                            )}
                            <Button type="submit" className="w-fit" loading={processing}>
                                Send request
                            </Button>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
