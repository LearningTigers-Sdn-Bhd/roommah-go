import { BookingDateField } from '@/components/pms/stays/booking-date-field';
import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { BookingSelect } from '@/components/pms/stays/booking-select';
import { DayUseFields } from '@/components/pms/stays/day-use-fields';
import { BookingChildAges } from '@/components/pms/stays/booking-child-ages';
import { CompanySelect, type BookingCompanyOption } from '@/components/pms/stays/booking-company';
import { CreditOverrideField } from '@/components/pms/stays/credit-override-field';
import { BookingExtras } from '@/components/pms/stays/booking-extras';
import { BookingGuestFields } from '@/components/pms/stays/booking-guest-fields';
import type { AddOnOption } from '@/components/pms/stays/stay-add-ons';
import { FreeStayFields, type StayOwnerOption } from '@/components/pms/stays/free-stay-fields';
import { StayClassificationPicker } from '@/components/pms/stays/stay-classification';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import type { AuthShared, EnumOption, RatePlanSummary, UnitSummary, UnitTypeSummary } from '@/types/pms';

type Props = {
    canOverrideCredit: boolean;
    guestMatchesUrl?: string;
    companies: BookingCompanyOption[];
    addOnOptions: AddOnOption[];
    marketSegments: { id: number; name: string }[];
    salesPeople: { id: number; name: string }[];
    stayKinds: EnumOption[];
    stayTypes?: EnumOption[];
    dayUseUrl?: string;
    businessDate?: string;
    canOverrideRates?: boolean;
    walkInStatuses?: EnumOption[];
    walkInPaymentMethods?: EnumOption[];
    eligibleOwners: StayOwnerOption[];
    unitTypes: UnitTypeSummary[];
    units: UnitSummary[];
    ratePlans: RatePlanSummary[];
    defaults: { arrivalDate: string; departureDate: string; adults: number };
    storeUrl: string;
    indexUrl: string;
};

export default function Create({
    guestMatchesUrl,
    canOverrideCredit,
    companies,
    addOnOptions,
    marketSegments,
    salesPeople,
    unitTypes,
    units,
    ratePlans,
    defaults,
    storeUrl,
    indexUrl,
    stayKinds,
    stayTypes,
    dayUseUrl,
    businessDate,
    canOverrideRates,
    walkInStatuses,
    walkInPaymentMethods,
    eligibleOwners,
}: Props) {
    const { props } = usePage<{ auth?: AuthShared }>();
    const currency = props.auth?.property?.currency ?? 'MYR';
    const [unitTypeId, setUnitTypeId] = useState(unitTypes[0] ? String(unitTypes[0].id) : '');
    const [stayType, setStayType] = useState('overnight');
    const dayUse = stayType === 'day_use';
    const [unitId, setUnitId] = useState('');
    const [ratePlanId, setRatePlanId] = useState(ratePlans[0] ? String(ratePlans[0].id) : '');
    const [childAges, setChildAges] = useState<string[]>([]);
    const [extras, setExtras] = useState({ chosen: [] as number[], declined: [] as number[] });

    const dayUseTypes = unitTypes.filter((ut) => ut.sell_unit !== 'bed');
    const unitTypeItems = (dayUse ? dayUseTypes : unitTypes).map((ut) => ({ label: ut.name, value: String(ut.id) }));
    const bedType = unitTypes.some((ut) => String(ut.id) === unitTypeId && ut.sell_unit === 'bed');
    const unitItems = [
        { label: 'Auto-assign first available unit', value: '' },
        ...units
            .filter((u) => !unitTypeId || String(u.unit_type_id) === unitTypeId)
            .map((u) => ({ label: u.name, value: String(u.id) })),
    ];
    const linkedPlans = ratePlans.filter((rp) => (rp.unit_type_ids ?? [rp.unit_type_id]).includes(Number(unitTypeId)));
    const ratePlanItems = linkedPlans
        .filter((rp) => rp.pricing_basis !== 'day_use')
        .map((rp) => ({
            label: rp.parent_rate_plan_id ? rp.name : `${rp.name} (${currency} ${rp.nightly_rate}/night)`,
            value: String(rp.id),
        }));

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
                    <CardDescription>Choose dates, a unit and a rate plan.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={storeUrl}
                        method="post"
                        className="flex flex-col gap-5"
                        transform={(data) => ({
                            ...data,
                            child_ages: childAges.map(Number),
                            children: childAges.length,
                            add_ons: extras.chosen.map((id) => ({ charge_item_id: id })),
                            declined_auto_add_ons: extras.declined,
                        })}
                    >
                        {({ errors, processing }) => (
                            <>
                                {stayTypes && dayUseUrl && dayUseTypes.length > 0 && (
                                    <BookingSelect
                                        name="stay_type"
                                        label="Stay type"
                                        options={stayTypes}
                                        value={stayType}
                                        onChange={(value) => {
                                            setStayType(value);
                                            if (value === 'day_use' && bedType) {
                                                setUnitTypeId(String(dayUseTypes[0].id));
                                                setUnitId('');
                                                setRatePlanId('');
                                            }
                                            setExtras({ chosen: [], declined: [] });
                                        }}
                                        error={errors.stay_type}
                                    />
                                )}
                                {companies.length > 0 && <CompanySelect companies={companies} />}
                                {errors.company_id && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.company_id}
                                    </p>
                                )}
                                <CreditOverrideField
                                    error={errors.credit_override_reason}
                                    canOverride={canOverrideCredit}
                                />
                                <BookingExtras
                                    options={
                                        dayUse
                                            ? addOnOptions.filter((item) => !item.charging_unit.endsWith('_night'))
                                            : addOnOptions
                                    }
                                    chosen={extras.chosen}
                                    declined={extras.declined}
                                    onChange={(chosen, declined) => setExtras({ chosen, declined })}
                                />
                                {errors.add_ons && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.add_ons}
                                    </p>
                                )}
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <BookingSelect
                                        name="unit_type_id"
                                        label="Unit type"
                                        options={unitTypeItems}
                                        value={unitTypeId}
                                        onChange={(value) => {
                                            setUnitTypeId(value);
                                            setUnitId('');
                                            setRatePlanId('');
                                        }}
                                        error={errors.unit_type_id}
                                    />
                                    {!dayUse && (
                                        <BookingSelect
                                            name="unit_id"
                                            label="Unit"
                                            options={unitItems}
                                            value={unitId}
                                            onChange={setUnitId}
                                            error={errors.unit_id}
                                        />
                                    )}
                                </div>
                                {!dayUse && (
                                    <>
                                        <BookingSelect
                                            name="rate_plan_id"
                                            label="Rate plan"
                                            options={ratePlanItems}
                                            value={
                                                ratePlanItems.some((item) => item.value === ratePlanId)
                                                    ? ratePlanId
                                                    : ratePlanItems[0]?.value
                                            }
                                            onChange={setRatePlanId}
                                            error={errors.rate_plan_id}
                                        />
                                        <FreeStayFields
                                            unit={unitId}
                                            kinds={stayKinds}
                                            owners={eligibleOwners}
                                            error={errors.owner_use_owner_id}
                                        />
                                    </>
                                )}
                                {marketSegments.length > 0 && (
                                    <StayClassificationPicker
                                        field="market_segment_id"
                                        label="Market segment"
                                        options={marketSegments}
                                        error={errors.market_segment_id}
                                    />
                                )}
                                {salesPeople.length > 0 && (
                                    <StayClassificationPicker
                                        field="sales_person_id"
                                        label="Sales person"
                                        options={salesPeople}
                                        error={errors.sales_person_id}
                                    />
                                )}
                                {dayUse && dayUseUrl && (
                                    <DayUseFields
                                        key={unitTypeId}
                                        url={dayUseUrl}
                                        unitType={unitTypeId}
                                        plans={linkedPlans}
                                        arrival={defaults.arrivalDate}
                                        currency={currency}
                                        errors={errors}
                                        businessDate={businessDate ?? defaults.arrivalDate}
                                        walkInStatuses={walkInStatuses ?? []}
                                        paymentMethods={walkInPaymentMethods ?? []}
                                        canOverrideRates={canOverrideRates ?? false}
                                    />
                                )}
                                <div className="grid gap-4 sm:grid-cols-3">
                                    {!dayUse && (
                                        <>
                                            <BookingDateField
                                                name="arrival_date"
                                                label="Arrival"
                                                defaultValue={defaults.arrivalDate}
                                                error={errors.arrival_date}
                                            />
                                            <BookingDateField
                                                name="departure_date"
                                                label="Departure"
                                                defaultValue={defaults.departureDate}
                                                error={errors.departure_date}
                                            />
                                        </>
                                    )}
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="adults">Adults</Label>
                                        <Input
                                            id="adults"
                                            name="adults"
                                            type="number"
                                            min={bedType && !dayUse ? 0 : 1}
                                            defaultValue={defaults.adults}
                                            required
                                        />
                                        {errors.adults && (
                                            <p className="text-sm text-destructive-foreground">{errors.adults}</p>
                                        )}
                                    </div>
                                </div>
                                <BookingChildAges ages={childAges} onChange={setChildAges} error={errors.child_ages} />
                                <BookingGuestFields
                                    matchesUrl={guestMatchesUrl}
                                    error={errors.guest_name || errors.guest_email || errors.guest_phone}
                                />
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
