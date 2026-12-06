import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    enquiry: {
        id: number;
        property_name: string;
        location: string;
        name: string;
        email: string;
        phone: string;
        unit_count: number;
        status: string;
        message: string;
    };
};

export default function Enquiry({ enquiry }: Props) {
    return (
        <AppLayout title={enquiry.property_name}>
            <Head title={enquiry.property_name} />
            <Link href="/admin/enquiries" className="self-start text-sm underline">
                All enquiries
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>Enquiry</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <p>
                        {enquiry.location} · {enquiry.unit_count} units
                    </p>
                    <p>
                        {enquiry.name} ·{' '}
                        <a href={`mailto:${enquiry.email}`} className="underline">
                            {enquiry.email}
                        </a>{' '}
                        · {enquiry.phone}
                    </p>
                    <p className="whitespace-pre-wrap">{enquiry.message}</p>
                    <p className="text-sm capitalize">Status {enquiry.status}</p>
                    <div className="flex flex-wrap gap-2">
                        {['new', 'contacted', 'closed']
                            .filter((status) => status !== enquiry.status)
                            .map((status) => (
                                <Form
                                    key={status}
                                    action={`/admin/enquiries/${enquiry.id}`}
                                    method="put"
                                    transform={() => ({ status })}
                                >
                                    {({ processing }) => (
                                        <Button type="submit" variant="outline" loading={processing}>
                                            Mark {status}
                                        </Button>
                                    )}
                                </Form>
                            ))}
                    </div>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
