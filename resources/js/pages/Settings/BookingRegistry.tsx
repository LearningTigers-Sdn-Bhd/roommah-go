import { Form, Head, Link } from '@inertiajs/react';

import { RegistryPicks, type RegistryPick } from '@/components/pms/booking/registry-picks';
import { BookingFormErrors, BookingSettingField } from '@/components/pms/booking/staff-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

export default function BookingRegistry({ base, entries }: { base: string; entries: RegistryPick[] }) {
    return (
        <AppLayout title="Shared booking content">
            <Head title="Shared booking content" />
            <Link href={base} className="text-sm underline">
                Booking website settings
            </Link>
            <div className="grid max-w-3xl gap-5">
                <RegistryPicks
                    entries={entries.filter((entry) => entry.kind === 'property_amenity')}
                    path={`${base}/registry`}
                    title="Property amenities"
                />
                <RegistryPicks
                    entries={entries.filter((entry) => entry.kind === 'nearby')}
                    path={`${base}/registry`}
                    title="Nearby places"
                />
                <Card>
                    <CardHeader>
                        <CardTitle>Suggest a nearby place</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Form action={`${base}/registry/nearby`} method="post" className="grid gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <BookingSettingField name="name" label="Place name" maxLength={120} />
                                    <BookingSettingField name="url" label="HTTPS link" type="url" maxLength={2048} />
                                    <BookingFormErrors errors={errors} />
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Suggest place
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
