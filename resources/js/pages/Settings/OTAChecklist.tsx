import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Item = { channel_code: string; status: 'requested' | 'host_connected' | 'verified'; notes: string | null };
type Props = {
    property: { code: string; name: string };
    items: Item[];
    options: { value: string; label: string }[];
    admin: boolean;
};
const statuses = [
    { value: 'requested', label: 'Requested' },
    { value: 'host_connected', label: 'Connected in Channex' },
];

export default function OTAChecklist({ property, items, options, admin }: Props) {
    const root = admin ? `/admin/properties/${property.code}` : `/p/${property.code}/settings`;
    return (
        <AppLayout title="OTA connection checklist">
            <Head title="OTA connection checklist" />
            <Link href={admin ? '/admin/properties' : `${root}/property`} className="self-start text-sm underline">
                {admin ? 'All properties' : 'Property settings'}
            </Link>
            <p className="text-sm text-muted-foreground">
                {property.name} · Track the channels you connect in Channex.
            </p>
            {options
                .filter((option) => !admin || items.some((item) => item.channel_code === option.value))
                .map((option) => {
                    const item = items.find((entry) => entry.channel_code === option.value);
                    const action = `${root}/ota-checklist/${option.value}`;
                    return (
                        <Card key={option.value}>
                            <CardHeader>
                                <CardTitle>{option.label}</CardTitle>
                            </CardHeader>
                            <CardContent>
                                {admin || item?.status === 'verified' ? (
                                    <div className="flex flex-col gap-2">
                                        <p>
                                            {item?.status === 'verified'
                                                ? 'Verified'
                                                : statuses.find((status) => status.value === item?.status)?.label}
                                        </p>
                                        {item?.notes && <p className="whitespace-pre-wrap">{item.notes}</p>}
                                        {admin && item?.status === 'host_connected' && (
                                            <Form action={action} method="put">
                                                {({ processing }) => (
                                                    <Button type="submit" variant="outline" loading={processing}>
                                                        Mark processed
                                                    </Button>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                ) : (
                                    <Form action={action} method="put" className="flex flex-col gap-3">
                                        {({ errors, processing }) => (
                                            <>
                                                <Label htmlFor={`ota-${option.value}`}>Status</Label>
                                                <Select
                                                    name="status"
                                                    defaultValue={item?.status ?? 'requested'}
                                                    items={statuses}
                                                >
                                                    <SelectTrigger id={`ota-${option.value}`} className="max-w-xs">
                                                        <SelectValue />
                                                    </SelectTrigger>
                                                    <SelectPopup>
                                                        {statuses.map((status) => (
                                                            <SelectItem key={status.value} value={status.value}>
                                                                {status.label}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectPopup>
                                                </Select>
                                                <Label htmlFor={`notes-${option.value}`}>Connection notes</Label>
                                                <textarea
                                                    id={`notes-${option.value}`}
                                                    name="notes"
                                                    maxLength={500}
                                                    defaultValue={item?.notes ?? ''}
                                                    className="rounded-lg border bg-background p-2 text-sm"
                                                />
                                                {(errors.status || errors.notes) && (
                                                    <p role="alert">{errors.status || errors.notes}</p>
                                                )}
                                                <Button
                                                    type="submit"
                                                    className="self-start"
                                                    variant="outline"
                                                    loading={processing}
                                                >
                                                    {item ? 'Save status' : 'Add to checklist'}
                                                </Button>
                                            </>
                                        )}
                                    </Form>
                                )}
                            </CardContent>
                        </Card>
                    );
                })}
            {admin && items.length === 0 && <p>No OTAs requested for this property.</p>}
        </AppLayout>
    );
}
