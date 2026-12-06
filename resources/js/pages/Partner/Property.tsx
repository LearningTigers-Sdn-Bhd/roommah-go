import { Head, Link } from '@inertiajs/react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = { property: { code: string; name: string; city: string | null; status: string; currency: string } };

export default function Property({ property }: Props) {
    return (
        <AppLayout title={property.name}>
            <Head title={property.name} />
            <Link href="/partner" className="self-start text-sm underline">
                All properties
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>{property.code}</CardTitle>
                </CardHeader>
                <CardContent className="flex gap-4 text-sm">
                    {property.city && <span>{property.city}</span>}
                    <span className="capitalize">{property.status.replaceAll('_', ' ')}</span>
                    <span>{property.currency}</span>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
