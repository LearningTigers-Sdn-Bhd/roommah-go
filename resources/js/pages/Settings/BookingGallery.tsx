import { Form, Head, Link } from '@inertiajs/react';

import type { UnitPhoto } from '@/components/pms/booking/booking-api';
import { RegistryPicks, type RegistryPick } from '@/components/pms/booking/registry-picks';
import { BookingFormErrors } from '@/components/pms/booking/staff-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = { title: string; base: string; unitBase: string; photos: UnitPhoto[]; amenities: RegistryPick[] };

export default function BookingGallery({ title, base, unitBase, photos, amenities }: Props) {
    return (
        <AppLayout title={`${title} booking content`}>
            <Head title={`${title} gallery`} />
            <Link href={base} className="text-sm underline">
                Booking website settings
            </Link>
            <div className="grid max-w-3xl gap-5">
                <Card>
                    <CardHeader>
                        <CardTitle>Unit gallery</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <PhotoForm path={`${unitBase}/photos`} />
                        {photos.map((photo) => (
                            <PhotoForm key={photo.id} path={`${unitBase}/photos/${photo.id}`} photo={photo} />
                        ))}
                    </CardContent>
                </Card>
                <RegistryPicks entries={amenities} path={`${unitBase}/amenities`} title="Unit amenities" />
            </div>
        </AppLayout>
    );
}

function PhotoForm({ path, photo }: { path: string; photo?: UnitPhoto }) {
    const id = `gallery-photo-${photo?.id ?? 'new'}`;
    return (
        <Form
            action={path}
            method={photo ? 'put' : 'post'}
            className="grid gap-3 rounded-lg border p-3"
            transform={(data) => ({
                ...data,
                active: photo ? data.active === 'on' : true,
                position: Number(data.position),
            })}
        >
            {({ errors, processing }) => (
                <>
                    {photo ? (
                        <img src={photo.url} alt={photo.alt_text} className="aspect-4/3 w-48 rounded-lg object-cover" />
                    ) : (
                        <div className="grid gap-1">
                            <Label htmlFor={id}>Image (JPEG, PNG or WebP, up to 2 MB)</Label>
                            <Input id={id} name="image" type="file" accept="image/jpeg,image/png,image/webp" required />
                        </div>
                    )}
                    <div className="grid gap-3 sm:grid-cols-2">
                        <div className="grid gap-1">
                            <Label htmlFor={`${id}-alt`}>Describe the photo</Label>
                            <Input
                                id={`${id}-alt`}
                                name="alt_text"
                                required
                                maxLength={180}
                                defaultValue={photo?.alt_text}
                            />
                        </div>
                        <div className="grid gap-1">
                            <Label htmlFor={`${id}-position`}>Display order</Label>
                            <Input
                                id={`${id}-position`}
                                name="position"
                                type="number"
                                min={0}
                                max={9999}
                                defaultValue={photo?.position ?? 0}
                            />
                        </div>
                    </div>
                    {photo && (
                        <Label className="flex items-center gap-2">
                            <input name="active" type="checkbox" defaultChecked={photo.active} /> Show in gallery
                        </Label>
                    )}
                    <BookingFormErrors errors={errors} />
                    <div>
                        <Button type="submit" variant={photo ? 'outline' : 'default'} loading={processing}>
                            {photo ? 'Save photo' : 'Upload photo'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
