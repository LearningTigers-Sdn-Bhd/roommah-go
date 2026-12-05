import { Form, Head, Link } from '@inertiajs/react';

import { BookingContentSettings, type BookingContent } from '@/components/pms/booking/staff-content';
import {
    BookingChoice,
    BookingFormErrors,
    BookingSettingField,
    type Choice,
} from '@/components/pms/booking/staff-fields';
import { BookingPublication } from '@/components/pms/booking/staff-publication';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Settings = {
    mode: 'microsite' | 'api';
    payment_mode: 'test' | 'live';
    published: boolean;
    title: string;
    description: string;
    template: string;
    hero_url: string;
    seo_title: string;
    seo_description: string;
    deposit_percent: string;
    cancellation_days: number;
    cancellation_percent: string;
};

type Props = {
    base: string;
    site: string;
    settings: Settings;
    unitTypes: { id: number; name: string }[];
    templates: Choice[];
    plans: { id: number; name: string; bookable_online: boolean }[];
    content: BookingContent[];
    contentOptions: Choice[];
    canPublish: boolean;
    canSwitchPayments: boolean;
    canManageAPI: boolean;
};

export default function BookingWebsite(props: Props) {
    const {
        base,
        site,
        settings,
        unitTypes,
        templates,
        plans,
        content,
        contentOptions,
        canPublish,
        canSwitchPayments,
        canManageAPI,
    } = props;
    return (
        <AppLayout title="Booking website">
            <Head title="Booking website settings" />
            <div className="grid max-w-3xl gap-5">
                <nav className="flex flex-wrap gap-4 text-sm" aria-label="Booking website settings">
                    <Link href={`${base}/cancellation-policy`} className="underline">
                        Cancellation policy
                    </Link>
                    <Link href={`${base}/registry`} className="underline">
                        Shared content
                    </Link>
                </nav>
                <BookingPublication
                    base={base}
                    site={site}
                    paymentMode={settings.payment_mode}
                    published={settings.published}
                    hosted={settings.mode === 'microsite'}
                    canPublish={canPublish}
                    canSwitchPayments={canSwitchPayments}
                />
                <Card>
                    <CardHeader>
                        <CardTitle>Website and deposit</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Form
                            action={base}
                            method="put"
                            className="grid gap-4"
                            transform={(data) => ({
                                ...data,
                                cancellation_days: settings.cancellation_days,
                                cancellation_percent: settings.cancellation_percent,
                            })}
                        >
                            {({ processing, errors }) => (
                                <>
                                    <BookingSettingField
                                        name="title"
                                        label="Website title"
                                        value={settings.title}
                                        maxLength={120}
                                    />
                                    <div className="grid gap-1">
                                        <Label htmlFor="description">Property introduction</Label>
                                        <textarea
                                            id="description"
                                            name="description"
                                            defaultValue={settings.description}
                                            rows={4}
                                            maxLength={3000}
                                            className="rounded-lg border bg-background p-2 text-sm"
                                        />
                                    </div>
                                    <BookingChoice
                                        id="template"
                                        name="template"
                                        label="Template"
                                        value={settings.template}
                                        choices={templates}
                                    />
                                    <BookingSettingField
                                        name="hero_url"
                                        label="Hero image HTTPS URL"
                                        value={settings.hero_url}
                                        type="url"
                                        maxLength={2048}
                                    />
                                    <BookingSettingField
                                        name="seo_title"
                                        label="Search title"
                                        value={settings.seo_title}
                                        maxLength={70}
                                    />
                                    <BookingSettingField
                                        name="seo_description"
                                        label="Search description"
                                        value={settings.seo_description}
                                        maxLength={160}
                                    />
                                    <div className="grid gap-4 sm:grid-cols-3">
                                        <BookingSettingField
                                            name="deposit_percent"
                                            label="Amount due at booking (%)"
                                            value={settings.deposit_percent}
                                            type="number"
                                            min={0.01}
                                            max={100}
                                            step="0.01"
                                        />
                                    </div>
                                    <BookingFormErrors errors={errors} />
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Save settings
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Upload a hero image</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Form action={`${base}/hero`} method="post" className="grid gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <Label htmlFor="booking-image">JPEG, PNG or WebP, up to 2 MB</Label>
                                    <Input
                                        id="booking-image"
                                        name="image"
                                        type="file"
                                        accept="image/jpeg,image/png,image/webp"
                                        required
                                    />
                                    <BookingFormErrors errors={errors} />
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Upload image
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Online rate plans</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-3">
                        {plans.length === 0 && <p>Create a rate plan before opening online booking.</p>}
                        {plans.map((plan) => (
                            <Form
                                key={plan.id}
                                action={`${base}/rate-plans/${plan.id}`}
                                method="put"
                                className="flex items-center justify-between gap-3"
                                transform={() => ({ bookable_online: !plan.bookable_online })}
                            >
                                {({ processing }) => (
                                    <>
                                        <span>{plan.name}</span>
                                        <Button type="submit" variant="outline" loading={processing}>
                                            {plan.bookable_online ? 'Stop selling online' : 'Sell online'}
                                        </Button>
                                    </>
                                )}
                            </Form>
                        ))}
                    </CardContent>
                </Card>
                {unitTypes.length > 0 && (
                    <Card>
                        <CardHeader>
                            <CardTitle>Unit galleries</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <ul className="grid gap-2 text-sm">
                                {unitTypes.map((unit) => (
                                    <li key={unit.id}>
                                        <Link className="underline" href={`${base}/units/${unit.id}/photos`}>
                                            {unit.name}
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </CardContent>
                    </Card>
                )}
                <BookingContentSettings base={base} content={content} choices={contentOptions} />
                {canManageAPI && (
                    <Link href={`${base}/client`} className="text-sm underline">
                        Manage booking API client
                    </Link>
                )}
            </div>
        </AppLayout>
    );
}
