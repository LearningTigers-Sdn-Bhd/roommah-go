import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { FreeStayFields, type StayOwnerOption } from '@/components/pms/stays/free-stay-fields';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { AuthShared, EnumOption, RatePlanSummary, UnitSummary, UnitTypeSummary } from '@/types/pms';

type Props = {
    stayKinds: EnumOption[];
    eligibleOwners: StayOwnerOption[];
    unitTypes: UnitTypeSummary[];
    units: UnitSummary[];
    ratePlans: RatePlanSummary[];
    defaults: { arrivalDate: string; departureDate: string; adults: number };
    storeUrl: string;
    indexUrl: string;
};

export default function Create({
    unitTypes,
    units,
    ratePlans,
    defaults,
    storeUrl,
    indexUrl,
    stayKinds,
    eligibleOwners,
}: Props) {
    const { props } = usePage<{ auth?: AuthShared }>();
    const currency = props.auth?.property?.currency ?? 'MYR';
    const [unitTypeId, setUnitTypeId] = useState(unitTypes[0] ? String(unitTypes[0].id) : '');
    const [unitId, setUnitId] = useState('');
    const [ratePlanId, setRatePlanId] = useState(ratePlans[0] ? String(ratePlans[0].id) : '');

    const unitTypeItems = unitTypes.map((ut) => ({ label: ut.name, value: String(ut.id) }));
    const unitItems = [
        { label: 'Auto-assign first available unit', value: '' },
        ...units
            .filter((u) => !unitTypeId || String(u.unit_type_id) === unitTypeId)
            .map((u) => ({ label: u.name, value: String(u.id) })),
    ];
    const ratePlanItems = ratePlans
        .filter((rp) => !unitTypeId || String(rp.unit_type_id) === unitTypeId)
        .map((rp) => ({ label: `${rp.name} (${currency} ${rp.nightly_rate}/night)`, value: String(rp.id) }));

    return (
        <AppLayout
            title="New booking"
            actions={
                <Link href={indexUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to stays
                </Link>
            }
        >
            <Head title="New booking" />
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Book a stay</CardTitle>
                    <CardDescription>
                        Server verifies unit availability and snapshots the nightly rate at booking time.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={storeUrl} method="post" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Unit type</Label>
                                        <Select
                                            name="unit_type_id"
                                            items={unitTypeItems}
                                            value={unitTypeId}
                                            onValueChange={(v) => setUnitTypeId(v ?? '')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue placeholder="Choose unit type" />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {unitTypeItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.unit_type_id && (
                                            <p className="text-sm text-destructive-foreground">{errors.unit_type_id}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Unit</Label>
                                        <Select
                                            name="unit_id"
                                            items={unitItems}
                                            value={unitId}
                                            onValueChange={(v) => setUnitId(v ?? '')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue placeholder="Auto-assign" />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {unitItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.unit_id && (
                                            <p className="text-sm text-destructive-foreground">{errors.unit_id}</p>
                                        )}
                                    </div>
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label>Rate plan</Label>
                                    <Select
                                        name="rate_plan_id"
                                        items={ratePlanItems}
                                        value={ratePlanId}
                                        onValueChange={(v) => setRatePlanId(v ?? '')}
                                    >
                                        <SelectTrigger>
                                            <SelectValue placeholder="Choose rate plan" />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {ratePlanItems.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    {errors.rate_plan_id && (
                                        <p className="text-sm text-destructive-foreground">{errors.rate_plan_id}</p>
                                    )}
                                </div>
                                <FreeStayFields
                                    unit={unitId}
                                    kinds={stayKinds}
                                    owners={eligibleOwners}
                                    error={errors.owner_use_owner_id}
                                />
                                <div className="grid gap-4 sm:grid-cols-3">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="arrival_date">Arrival</Label>
                                        <Input
                                            id="arrival_date"
                                            name="arrival_date"
                                            type="date"
                                            defaultValue={defaults.arrivalDate}
                                            required
                                        />
                                        {errors.arrival_date && (
                                            <p className="text-sm text-destructive-foreground">{errors.arrival_date}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="departure_date">Departure</Label>
                                        <Input
                                            id="departure_date"
                                            name="departure_date"
                                            type="date"
                                            defaultValue={defaults.departureDate}
                                            required
                                        />
                                        {errors.departure_date && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.departure_date}
                                            </p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="adults">Adults</Label>
                                        <Input
                                            id="adults"
                                            name="adults"
                                            type="number"
                                            min={1}
                                            defaultValue={defaults.adults}
                                            required
                                        />
                                        {errors.adults && (
                                            <p className="text-sm text-destructive-foreground">{errors.adults}</p>
                                        )}
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="guest_name">Guest name</Label>
                                        <Input id="guest_name" name="guest_name" required placeholder="Farah Lim" />
                                        {errors.guest_name && (
                                            <p className="text-sm text-destructive-foreground">{errors.guest_name}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="guest_email">Guest email (optional)</Label>
                                        <Input
                                            id="guest_email"
                                            name="guest_email"
                                            type="email"
                                            placeholder="farah@example.com"
                                        />
                                        {errors.guest_email && (
                                            <p className="text-sm text-destructive-foreground">{errors.guest_email}</p>
                                        )}
                                    </div>
                                </div>
                                <div className="flex justify-end gap-2">
                                    <Link href={indexUrl} className={buttonVariants({ variant: 'outline' })}>
                                        Cancel
                                    </Link>
                                    <Button type="submit" loading={processing}>
                                        Create booking
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
