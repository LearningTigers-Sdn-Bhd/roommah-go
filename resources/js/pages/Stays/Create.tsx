import {
    PackageActivityFields,
    packageActivityPicks,
    type PackageActivityOption,
} from '@/components/pms/stays/package-activity-fields';
import { addBookingDays } from '@/lib/booking-dates';
import { BookingDatesAndAdults } from '@/components/pms/stays/booking-dates-and-adults';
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
import { BookingClassifications } from '@/components/pms/stays/stay-classification';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
    activityOptions: PackageActivityOption[] | null;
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
    activityOptions,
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
    const [arrival, setArrival] = useState(defaults.arrivalDate);
    const [departure, setDeparture] = useState(defaults.departureDate);
    const [adults, setAdults] = useState(String(defaults.adults));
    const [activitySelection, setActivitySelection] = useState<Record<number, boolean>>({});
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
        .filter((rp) => rp.pricing_basis !== 'day_use' && rp.fixed_nights !== 0)
        .map((rp) => ({
            label:
                rp.parent_rate_plan_id || rp.fixed_nights
                    ? rp.name
                    : `${rp.name} (${currency} ${rp.nightly_rate}/night)`,
            value: String(rp.id),
        }));

    const selectedRateId = ratePlanItems.some((item) => item.value === ratePlanId)
        ? ratePlanId
        : ratePlanItems[0]?.value;
    const fixedNights = linkedPlans.find((plan) => String(plan.id) === selectedRateId)?.fixed_nights;
    const shownDeparture = fixedNights ? addBookingDays(arrival, fixedNights) : departure;
    const activities = dayUse
        ? []
        : (activityOptions ?? []).filter((activity) => String(activity.rate_plan_id) === selectedRateId);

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
                            package_activities: packageActivityPicks(
                                activities,
                                activitySelection,
                                arrival,
                                shownDeparture,
                            ),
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
                                            value={selectedRateId}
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
                                <BookingClassifications
                                    marketSegments={marketSegments}
                                    salesPeople={salesPeople}
                                    errors={errors}
                                />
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
                                        adults={adults}
                                        childAges={childAges}
                                    />
                                )}
                                <BookingDatesAndAdults
                                    dayUse={dayUse}
                                    bedType={bedType}
                                    arrival={arrival}
                                    departure={shownDeparture}
                                    fixedDeparture={Boolean(fixedNights)}
                                    adults={adults}
                                    setArrival={setArrival}
                                    setDeparture={setDeparture}
                                    setAdults={setAdults}
                                    errors={errors}
                                />
                                <BookingChildAges ages={childAges} onChange={setChildAges} error={errors.child_ages} />
                                <PackageActivityFields
                                    options={activities}
                                    selection={activitySelection}
                                    onChange={setActivitySelection}
                                    error={errors.package_activities}
                                />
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
