import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    property: { code: string; name: string; partner_id: number | null };
    partners: { id: number; name: string }[];
};

export default function PartnerAssignment({ property, partners }: Props) {
    const options = [
        { value: '0', label: 'Direct property' },
        ...partners.map((partner) => ({ value: String(partner.id), label: partner.name })),
    ];
    return (
        <AppLayout title={`Partner for ${property.name}`}>
            <Head title="Move property" />
            <Link href="/admin/properties" className="self-start text-sm underline">
                All properties
            </Link>
            <Card className="max-w-xl">
                <CardContent>
                    <Form
                        action={`/admin/properties/${property.code}/partner`}
                        method="put"
                        className="flex flex-col gap-3"
                    >
                        {({ processing }) => (
                            <>
                                <Label htmlFor="target-partner">Partner</Label>
                                <Select
                                    name="partner_id"
                                    items={options}
                                    defaultValue={String(property.partner_id ?? 0)}
                                >
                                    <SelectTrigger id="target-partner">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {options.map((option) => (
                                            <SelectItem key={option.value} value={option.value}>
                                                {option.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                                <p className="text-sm text-muted-foreground">
                                    Moving a property issues a new code. Links with the old code stop working.
                                </p>
                                <Button type="submit" className="self-start" loading={processing}>
                                    Save partner
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
