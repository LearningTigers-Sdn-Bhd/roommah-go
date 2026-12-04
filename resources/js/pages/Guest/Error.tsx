import { Head } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { GuestLayout } from '@/layouts/guest-layout';

type Props = {
    heading: string;
    message: string;
};

export default function GuestError({ heading, message }: Props) {
    return (
        <GuestLayout>
            <Head title={heading} />
            <Card>
                <CardHeader>
                    <CardTitle>{heading}</CardTitle>
                    <CardDescription>Pre-check-in link could not be opened.</CardDescription>
                </CardHeader>
                <CardContent>
                    <p className="text-sm text-foreground">{message}</p>
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
