import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { BookingSelect } from '@/components/pms/stays/booking-select';
import { CompanySelect, type BookingCompanyOption } from '@/components/pms/stays/booking-company';

import {
    PackageActivityFields,
    packageActivityPicks,
    type PackageActivityOption,
} from '@/components/pms/stays/package-activity-fields';
import { PackageBookingPrice } from '@/components/pms/stays/package-booking-price';
import { addBookingDays } from '@/lib/booking-dates';

import { PackageLegCard, type PackageLegInput, type PackageLegMeta } from '@/components/pms/stays/package-leg-card';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type PackageOption = {
    id: number;
    name: string;
    fixedNights: number;
    legs: PackageLegMeta[];
    activities?: PackageActivityOption[];
};

type Props = {
    packages: PackageOption[];
    companies: BookingCompanyOption[];
    bookingSources: { id: number; name: string }[];
    currency: string;
    businessDate: string;
    storeUrl: string;
    quoteUrl: string;
    propertyId: number;
    canOverride: boolean;
    listUrl: string;
};

function buildInitialLegs(pkg: PackageOption | undefined, start: string): PackageLegInput[] {
    if (!pkg) return [];
    let cursor = start;
    return pkg.legs.map((leg) => {
        const arrival = cursor;
        const departure = addBookingDays(arrival, Math.max(1, leg.defaultNights));
        cursor = departure;
        return {
            property_id: leg.propertyId,
            hotel_name: leg.propertyId ? null : (leg.thirdPartyName ?? leg.propertyName),
            confirmation_number: null,
            arrival_date: arrival,
            departure_date: departure,
            lines: leg.propertyId ? [{ unit_type_id: leg.unitTypes[0]?.id ?? 0, adults: 2, child_ages: [] }] : [],
            activities: [],
        };
    });
}

export default function CreatePackage({
    packages,
    companies,
    bookingSources,
    currency,
    businessDate,
    storeUrl,
    listUrl,
    quoteUrl,
    propertyId,
    canOverride,
}: Props) {
    const first = packages[0];
    const [selectedId, setSelectedId] = useState<number>(first?.id ?? 0);
    const activePkg = packages.find((p) => p.id === selectedId);
    const [activitySelection, setActivitySelection] = useState<Record<number, boolean>>({});
    const form = useForm({
        rate_plan_id: first?.id ?? 0,
        guest_name: '',
        company_id: '',
        booking_source_id: '',
        external_reference: '',
        guest_email: '',
        guest_phone: '',
        override_total: '',
        override_reason: '',
        notes: '',
        legs: buildInitialLegs(first, businessDate),
    });

    const sellerLeg = form.data.legs.find((leg) => leg.property_id === propertyId);
    const pkgItems = packages.map((p) => ({ value: String(p.id), label: `${p.name} (${p.fixedNights}n)` }));

    function selectPackage(id: number) {
        setSelectedId(id);
        const pkg = packages.find((p) => p.id === id);
        form.setData({ ...form.data, rate_plan_id: id, legs: buildInitialLegs(pkg, businessDate) });
    }

    function updateLeg(index: number, patch: Partial<PackageLegInput>) {
        form.setData(
            'legs',
            form.data.legs.map((leg, i) => (i === index ? { ...leg, ...patch } : leg)),
        );
    }

    return (
        <AppLayout
            title="New package booking"
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Stays
                </Link>
            }
        >
            <Head title="New package booking" />
            {packages.length === 0 ? (
                <Card>
                    <CardContent className="py-6 text-sm text-muted-foreground">
                        No multi-property packages are configured for this property yet.
                    </CardContent>
                </Card>
            ) : (
                <form
                    className="grid gap-4 lg:grid-cols-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform((data) => ({
                            ...data,
                            company_id: data.company_id ? Number(data.company_id) : null,
                            booking_source_id: data.booking_source_id ? Number(data.booking_source_id) : null,
                            guest_email: data.guest_email || null,
                            guest_phone: data.guest_phone || null,
                            override_total: data.override_total || null,
                            override_reason: data.override_reason || null,
                            notes: data.notes || null,
                            legs: data.legs.map((leg) => ({
                                ...leg,
                                lines: leg.lines.map((line) => ({ ...line, child_ages: line.child_ages.map(Number) })),
                                activities:
                                    leg.property_id === propertyId
                                        ? packageActivityPicks(
                                              activePkg?.activities ?? [],
                                              activitySelection,
                                              leg.arrival_date,
                                              leg.departure_date,
                                          )
                                        : [],
                            })),
                        }));
                        form.post(storeUrl);
                    }}
                >
                    <div className="flex flex-col gap-4 lg:col-span-2">
                        <Card>
                            <CardHeader>
                                <CardTitle>Package &amp; booker</CardTitle>
                            </CardHeader>
                            <CardContent className="grid gap-4 sm:grid-cols-2">
                                <div className="grid gap-1.5 sm:col-span-2">
                                    <Label htmlFor="pkg-select">Package</Label>
                                    <Select
                                        name="rate_plan_id"
                                        items={pkgItems}
                                        value={String(selectedId)}
                                        onValueChange={(v) => v && selectPackage(Number(v))}
                                    >
                                        <SelectTrigger id="pkg-select">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {pkgItems.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                {companies?.length > 0 && (
                                    <CompanySelect
                                        companies={companies}
                                        value={form.data.company_id}
                                        onChange={(value) => form.setData('company_id', value)}
                                    />
                                )}
                                <BookingSelect
                                    name="booking_source_id"
                                    label="Booking source"
                                    options={[
                                        { value: '', label: 'No source' },
                                        ...(bookingSources ?? []).map((source) => ({
                                            value: String(source.id),
                                            label: source.name,
                                        })),
                                    ]}
                                    value={form.data.booking_source_id}
                                    onChange={(value) => form.setData('booking_source_id', value)}
                                />
                                {form.data.booking_source_id && (
                                    <Label className="grid gap-1.5">
                                        External reference
                                        <Input
                                            value={form.data.external_reference}
                                            onChange={(event) => form.setData('external_reference', event.target.value)}
                                        />
                                    </Label>
                                )}
                                <Label className="grid gap-1.5">
                                    Guest name
                                    <Input
                                        value={form.data.guest_name}
                                        onChange={(e) => form.setData('guest_name', e.target.value)}
                                        required
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Guest email
                                    <Input
                                        type="email"
                                        value={form.data.guest_email}
                                        onChange={(e) => form.setData('guest_email', e.target.value)}
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Guest phone
                                    <Input
                                        value={form.data.guest_phone}
                                        onChange={(e) => form.setData('guest_phone', e.target.value)}
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Notes
                                    <Input
                                        value={form.data.notes}
                                        onChange={(e) => form.setData('notes', e.target.value)}
                                    />
                                </Label>
                            </CardContent>
                        </Card>

                        {form.data.legs.map((leg, i) => (
                            <PackageLegCard
                                key={i}
                                index={i}
                                leg={leg}
                                meta={activePkg?.legs[i]}
                                onUpdate={(patch) => updateLeg(i, patch)}
                            />
                        ))}
                        <PackageActivityFields
                            options={activePkg?.activities ?? []}
                            selection={activitySelection}
                            onChange={setActivitySelection}
                        />
                    </div>

                    <div className="flex flex-col gap-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Summary &amp; override</CardTitle>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-4">
                                <PackageBookingPrice
                                    url={quoteUrl}
                                    currency={currency}
                                    body={{
                                        rate_plan_id: selectedId,
                                        start_date: form.data.legs[0]?.arrival_date,
                                        rooms: sellerLeg?.lines.map((line) => ({
                                            ...line,
                                            child_ages: line.child_ages.map(Number),
                                        })),
                                    }}
                                    canOverride={canOverride}
                                    total={form.data.override_total}
                                    reason={form.data.override_reason}
                                    changeTotal={(value) => form.setData('override_total', value)}
                                    changeReason={(value) => form.setData('override_reason', value)}
                                />
                                {Object.entries(form.errors).map(([field, message]) => (
                                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                        {message}
                                    </p>
                                ))}
                                <Button type="submit" loading={form.processing} disabled={form.processing}>
                                    Create package booking
                                </Button>
                            </CardContent>
                        </Card>
                    </div>
                </form>
            )}
        </AppLayout>
    );
}
