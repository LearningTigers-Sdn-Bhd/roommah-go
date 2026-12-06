import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';

import { PropertyBatch } from '@/components/pms/partners/property-batch';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Partner = {
    id: number;
    name: string;
    code_prefix: string;
    signup_code: string;
    status: string;
    can_create_properties: boolean;
};

export default function Partners({ partners }: { partners: Partner[] }) {
    const [batch, setBatch] = useState<number | null>(null);
    return (
        <AppLayout title="Partners">
            <Head title="Partners" />
            <Card>
                <CardHeader>
                    <CardTitle>Invite a partner</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form
                        action="/admin/partners"
                        method="post"
                        resetOnSuccess
                        className="grid items-end gap-3 md:grid-cols-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="partner-name">Partner name</Label>
                                    <Input id="partner-name" name="name" required />
                                    {errors.name && <p role="alert">{errors.name}</p>}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="partner-prefix">Property code prefix</Label>
                                    <Input id="partner-prefix" name="prefix" maxLength={2} required />
                                    {errors.prefix && <p role="alert">{errors.prefix}</p>}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="partner-email">Email address</Label>
                                    <Input id="partner-email" name="email" type="email" required />
                                    {errors.email && <p role="alert">{errors.email}</p>}
                                </div>
                                <Button type="submit" loading={processing}>
                                    Send invitation
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            {partners.map((partner) => (
                <Card key={partner.id}>
                    <CardHeader>
                        <CardTitle>
                            {partner.name} · {partner.code_prefix}
                        </CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-wrap items-center gap-3">
                        <p className="text-sm capitalize">{partner.status}</p>
                        {partner.status === 'active' && (
                            <>
                                <span className="font-mono text-sm">/join/{partner.signup_code}</span>
                                <Form
                                    action={`/admin/partners/${partner.id}`}
                                    method="put"
                                    transform={() => ({ allowed: !partner.can_create_properties })}
                                >
                                    {({ processing }) => (
                                        <Button type="submit" variant="outline" loading={processing}>
                                            {partner.can_create_properties
                                                ? 'Disable partner creation'
                                                : 'Allow partner creation'}
                                        </Button>
                                    )}
                                </Form>
                                <Button
                                    type="button"
                                    variant="outline"
                                    onClick={() => setBatch(batch === partner.id ? null : partner.id)}
                                >
                                    Bulk create properties
                                </Button>
                            </>
                        )}
                    </CardContent>
                    {batch === partner.id && (
                        <CardContent>
                            <PropertyBatch action={`/admin/partners/${partner.id}/property-batches`} />
                        </CardContent>
                    )}
                </Card>
            ))}
        </AppLayout>
    );
}
