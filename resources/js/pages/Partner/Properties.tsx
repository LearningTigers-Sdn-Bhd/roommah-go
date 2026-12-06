import { Head, Link } from '@inertiajs/react';

import { PropertyBatch } from '@/components/pms/partners/property-batch';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    partner: { name: string; can_create_properties: boolean };
    properties: { code: string; name: string; status: string }[];
    signupUrl: string;
    page: number;
    more: boolean;
};

export default function Properties({ partner, properties, signupUrl, page, more }: Props) {
    return (
        <AppLayout title={partner.name}>
            <Head title="Partner properties" />
            <Card>
                <CardHeader>
                    <CardTitle>Property signup link</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-wrap gap-3">
                    <Link href={new URL(signupUrl).pathname} className="break-all font-mono text-sm underline">
                        {signupUrl}
                    </Link>
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => void navigator.clipboard.writeText(signupUrl)}
                    >
                        Copy link
                    </Button>
                </CardContent>
            </Card>
            {partner.can_create_properties && <PropertyBatch action="/partner/property-batches" />}
            <Card>
                <CardHeader>
                    <CardTitle>Properties</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-3">
                    {properties.length === 0 && <p>Share your signup link to add a property.</p>}
                    {properties.map((prop) => (
                        <Link
                            key={prop.code}
                            href={`/partner/properties/${prop.code}`}
                            className="flex flex-wrap justify-between gap-2 border-b pb-2"
                        >
                            <span>
                                {prop.name} · {prop.code}
                            </span>
                            <span className="capitalize">{prop.status.replaceAll('_', ' ')}</span>
                        </Link>
                    ))}
                    <div className="flex gap-3">
                        {page > 1 && (
                            <Link href={`/partner?page=${page - 1}`} className="underline">
                                Previous
                            </Link>
                        )}
                        {more && (
                            <Link href={`/partner?page=${page + 1}`} className="underline">
                                Next
                            </Link>
                        )}
                    </div>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
