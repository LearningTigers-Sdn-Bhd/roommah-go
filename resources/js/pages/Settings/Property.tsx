import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    property: {
        code: string;
        name: string;
        currency: string;
        city: string | null;
        address_line1: string | null;
        property_type: string | null;
        contact_email: string | null;
        contact_phone: string | null;
    };
    setting: {
        time_zone: string;
        default_locale: string;
        check_in_time: string;
        check_out_time: string;
        weekend_nights: string;
        allow_support_money_corrections: boolean;
    };
    localeOptions: EnumOption[];
    propertyTypeOptions: EnumOption[];
    canEditTimeZone: boolean;
    canEditSupportMoney: boolean;
    weekendOptions: EnumOption[];
    updateUrl: string;
    onlinePaymentsEnabled: boolean;
};

export default function Property({
    property,
    setting,
    localeOptions,
    propertyTypeOptions,
    canEditTimeZone,
    canEditSupportMoney,
    weekendOptions,
    updateUrl,
    onlinePaymentsEnabled,
}: Props) {
    const [propertyType, setPropertyType] = useState(property.property_type);
    const [locale, setLocale] = useState(setting.default_locale);
    const [weekend, setWeekend] = useState(setting.weekend_nights);

    return (
        <AppLayout
            title="Property settings"
            actions={
                <Link
                    href={`/p/${property.code}/settings/ota-checklist`}
                    className={buttonVariants({ variant: 'outline' })}
                >
                    OTA checklist
                </Link>
            }
        >
            <Head title="Property settings" />
            {!onlinePaymentsEnabled && (
                <div
                    role="alert"
                    className="max-w-2xl rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm text-foreground"
                >
                    Online payments are off: Curlec keys are not set.
                </div>
            )}
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>{property.name}</CardTitle>
                    <CardDescription>
                        Code {property.code} · Currency {property.currency} · Time zone {setting.time_zone}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={updateUrl} method="put" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="name">Property name</Label>
                                        <Input id="name" name="name" defaultValue={property.name} required />
                                        {errors.name && (
                                            <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="city">City</Label>
                                        <Input id="city" name="city" defaultValue={property.city ?? ''} />
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="property-type">Property type</Label>
                                        <Select
                                            name="property_type"
                                            items={propertyTypeOptions}
                                            value={propertyType}
                                            onValueChange={setPropertyType}
                                        >
                                            <SelectTrigger id="property-type">
                                                <SelectValue placeholder="Choose a property type" />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {propertyTypeOptions.map((option) => (
                                                    <SelectItem key={option.value} value={option.value}>
                                                        {option.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.property_type && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.property_type}
                                            </p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="address-line1">Street address</Label>
                                        <Input
                                            id="address-line1"
                                            name="address_line1"
                                            defaultValue={property.address_line1 ?? ''}
                                        />
                                        {errors.address_line1 && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.address_line1}
                                            </p>
                                        )}
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="contact_email">Contact email</Label>
                                        <Input
                                            id="contact_email"
                                            name="contact_email"
                                            type="email"
                                            defaultValue={property.contact_email ?? ''}
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="contact_phone">Contact phone</Label>
                                        <Input
                                            id="contact_phone"
                                            name="contact_phone"
                                            defaultValue={property.contact_phone ?? ''}
                                        />
                                    </div>
                                </div>
                                {canEditTimeZone && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="time-zone">Property time zone</Label>
                                        <Input
                                            id="time-zone"
                                            name="time_zone"
                                            defaultValue={setting.time_zone}
                                            required
                                        />
                                        <p className="text-sm text-muted-foreground">
                                            Use an IANA name such as Asia/Kuala_Lumpur or Asia/Kuching.
                                        </p>
                                        {errors.time_zone && (
                                            <p className="text-sm text-destructive-foreground">{errors.time_zone}</p>
                                        )}
                                    </div>
                                )}
                                <div id="check-in" className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="check_in_time">Check-in time</Label>
                                        <Input
                                            id="check_in_time"
                                            type="time"
                                            name="check_in_time"
                                            defaultValue={setting.check_in_time}
                                            required
                                        />
                                        {errors.check_in_time && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.check_in_time}
                                            </p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="check_out_time">Check-out time</Label>
                                        <Input
                                            id="check_out_time"
                                            type="time"
                                            name="check_out_time"
                                            defaultValue={setting.check_out_time}
                                            required
                                        />
                                        {errors.check_out_time && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.check_out_time}
                                            </p>
                                        )}
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Default language</Label>
                                        <Select
                                            name="default_locale"
                                            items={localeOptions}
                                            value={locale}
                                            onValueChange={(v) => setLocale(v ?? 'en')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {localeOptions.map((opt) => (
                                                    <SelectItem key={opt.value} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Weekend nights</Label>
                                        <Select
                                            name="weekend_nights"
                                            items={weekendOptions}
                                            value={weekend}
                                            onValueChange={(v) => setWeekend(v ?? 'fri_sat')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {weekendOptions.map((opt) => (
                                                    <SelectItem key={opt.value} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                </div>
                                <div className="flex justify-end">
                                    <Button type="submit" loading={processing}>
                                        Save settings
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            {canEditSupportMoney && (
                <Card className="max-w-2xl">
                    <CardHeader>
                        <CardTitle>Support refunds and voids</CardTitle>
                        <CardDescription>
                            {setting.allow_support_money_corrections
                                ? 'Allowed during support access.'
                                : 'Blocked during support access.'}
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Form
                            action={`/p/${property.code}/settings/support`}
                            method="put"
                            transform={() => ({ allowed: !setting.allow_support_money_corrections })}
                        >
                            {({ processing }) => (
                                <Button type="submit" variant="outline" loading={processing}>
                                    {setting.allow_support_money_corrections
                                        ? 'Block refunds and voids'
                                        : 'Allow refunds and voids'}
                                </Button>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            )}
        </AppLayout>
    );
}
