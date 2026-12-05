import { Head, Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = { propertyName: string; businessDate: string; staysUrl: string };

export default function Live({ propertyName, businessDate, staysUrl }: Props) {
    return (
        <AppLayout title="Your property is live">
            <Head title="Your property is live" />
            <Card className="max-w-xl">
                <CardHeader>
                    <CardTitle>{propertyName}</CardTitle>
                    <CardDescription>Business date {businessDate}</CardDescription>
                </CardHeader>
                <CardContent>
                    <Link href={staysUrl} className={buttonVariants()}>
                        View stays
                    </Link>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
