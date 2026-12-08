import { dayUsePlanOptions } from '@/components/pms/stays/day-use-plan-options';
import { BookingDateField } from '@/components/pms/stays/booking-date-field';
import { Head, Link, router, usePage } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import { BookingSelect } from '@/components/pms/stays/booking-select';
import type { EnumOption, RatePlanSummary } from '@/types/pms';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type NamedOption = { id: number; name: string; sell_unit?: 'unit' | 'bed' };
type UnitOption = { id: number; name: string; unit_type_id: number };

type Props = {
    mode: 'past' | 'migrated' | 'old';
    goLiveDate: string;
    businessDate: string;
    canEnterMigratedStay: boolean;
    unitTypes: NamedOption[];
    units: UnitOption[];
    ratePlans: RatePlanSummary[];
    stayTypes: EnumOption[];
    storeUrl: string;
    staysUrl: string;
};

export default function CreatePast({
    mode: initialMode,
    goLiveDate,
    businessDate,
    canEnterMigratedStay,
    unitTypes,
    units,
    ratePlans,
    stayTypes,
    storeUrl,
    staysUrl,
}: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const [mode, setMode] = useState<'past' | 'migrated' | 'old'>(initialMode);
    const [stayType, setStayType] = useState('overnight');
    const dayUse = mode === 'past' && stayType === 'day_use';
    const [start, setStart] = useState('');
    const [end, setEnd] = useState('');
    const [price, setPrice] = useState('');
    const [alreadyCheckedOut, setAlreadyCheckedOut] = useState(initialMode === 'old');
    const [unitTypeId, setUnitTypeId] = useState(String(unitTypes[0]?.id ?? ''));
    const [unitId, setUnitId] = useState(String(units[0]?.id ?? ''));
    const [ratePlanId, setRatePlanId] = useState(String(ratePlans[0]?.id ?? ''));
    const [arrivalDate, setArrivalDate] = useState('');
    const [departureDate, setDepartureDate] = useState('');
    const [guestName, setGuestName] = useState('');
    const [reason, setReason] = useState('');
    const [oldFolio, setOldFolio] = useState<'one_amount' | 'copy_line_by_line'>('one_amount');
    const [openingAmount, setOpeningAmount] = useState('');
    const [legacyNumber, setLegacyNumber] = useState('');
    const [submitting, setSubmitting] = useState(false);

    const dayUseTypes = unitTypes.filter((ut) => ut.sell_unit !== 'bed');
    const availableTypes = dayUse ? dayUseTypes : unitTypes;
    const chosenType = availableTypes.some((ut) => String(ut.id) === unitTypeId)
        ? unitTypeId
        : String(availableTypes[0]?.id ?? '');
    const unitOptions = units.filter((unit) => String(unit.unit_type_id) === chosenType);
    const chosenUnit = unitOptions.some((unit) => String(unit.id) === unitId)
        ? unitId
        : String(unitOptions[0]?.id ?? '');
    const { entered, choices } = dayUsePlanOptions(ratePlans, chosenType, true);
    const plans = dayUse
        ? choices
        : ratePlans.filter((plan) => plan.pricing_basis !== 'day_use' && plan.fixed_nights !== 0);
    const chosenPlan = plans.some((plan) => String(plan.id) === ratePlanId) ? ratePlanId : String(plans[0]?.id ?? '');

    const onSubmit = (e: FormEvent) => {
        e.preventDefault();
        setSubmitting(true);
        router.post(
            storeUrl,
            {
                mode,
                already_checked_out: mode === 'old' || dayUse || alreadyCheckedOut,
                stay_type: dayUse ? 'day_use' : 'overnight',
                arrival_time: dayUse ? start : '',
                departure_time: dayUse ? end : '',
                override_total: dayUse && price ? price : '',
                unit_type_id: Number(chosenType),
                unit_id: chosenUnit ? Number(chosenUnit) : null,
                rate_plan_id: Number(chosenPlan),
                arrival_date: arrivalDate,
                departure_date: departureDate,
                adults: 2,
                guest_name: guestName,
                reason,
                old_folio: oldFolio,
                opening_amount: openingAmount,
                legacy_number: legacyNumber,
            },
            { onFinish: () => setSubmitting(false) },
        );
    };

    const errorMessage = page.props.errors?.past_stay ?? page.props.errors?.mode ?? null;

    return (
        <AppLayout
            title="Past & Migrated Stays"
            actions={
                <Link href={staysUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to stays
                </Link>
            }
        >
            <Head title="Past & Migrated Stays" />
            {errorMessage && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2.5 text-sm text-destructive-foreground"
                >
                    {errorMessage}
                </div>
            )}
            <form onSubmit={onSubmit} className="flex flex-col gap-4">
                <Card>
                    <CardHeader>
                        <CardTitle>Enter a stay that began before {businessDate}</CardTitle>
                        <CardDescription>
                            Go-live date: {goLiveDate}. Nights before go-live are never charged.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-4 sm:grid-cols-2">
                        <BookingSelect
                            name="mode"
                            label="Stay mode"
                            value={mode}
                            options={[
                                { value: 'past', label: 'Past stay (entered late)' },
                                ...(canEnterMigratedStay
                                    ? [
                                          { value: 'migrated', label: 'Migrated stay (began before go-live)' },
                                          { value: 'old', label: 'Old stay (ended before go-live)' },
                                      ]
                                    : []),
                            ]}
                            onChange={(value) => setMode(value as Props['mode'])}
                        />
                        {mode === 'past' && dayUseTypes.length > 0 && (
                            <BookingSelect
                                name="stay_type"
                                label="Stay type"
                                options={stayTypes}
                                value={stayType}
                                onChange={setStayType}
                            />
                        )}
                        {mode !== 'old' && !dayUse && (
                            <label className="flex items-center gap-2 self-end pb-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={alreadyCheckedOut}
                                    onChange={(e) => setAlreadyCheckedOut(e.target.checked)}
                                />
                                Guest already checked out
                            </label>
                        )}
                        <BookingDateField
                            name="arrival_date"
                            label="Checked in"
                            value={arrivalDate}
                            onChange={setArrivalDate}
                        />
                        {dayUse ? (
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Label className="grid gap-1.5">
                                    Start
                                    <Input
                                        type="time"
                                        value={start}
                                        onChange={(e) => setStart(e.target.value)}
                                        required
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    End
                                    <Input type="time" value={end} onChange={(e) => setEnd(e.target.value)} required />
                                </Label>
                            </div>
                        ) : (
                            <BookingDateField
                                name="departure_date"
                                label="Departure"
                                value={departureDate}
                                onChange={setDepartureDate}
                            />
                        )}
                        <BookingSelect
                            name="unit_type_id"
                            label="Unit type"
                            value={chosenType}
                            options={availableTypes.map((unit) => ({ value: String(unit.id), label: unit.name }))}
                            onChange={(value) => {
                                setUnitTypeId(value);
                                setUnitId(String(units.find((unit) => String(unit.unit_type_id) === value)?.id ?? ''));
                            }}
                        />
                        <BookingSelect
                            name="unit_id"
                            label="Unit"
                            value={chosenUnit}
                            options={unitOptions.map((unit) => ({ value: String(unit.id), label: unit.name }))}
                            onChange={setUnitId}
                        />
                        <BookingSelect
                            name="rate_plan_id"
                            label="Rate plan"
                            value={chosenPlan}
                            options={plans.map((plan) => ({ value: String(plan.id), label: plan.name }))}
                            onChange={setRatePlanId}
                        />
                        {dayUse && (
                            <Label className="grid gap-1.5">
                                Price
                                <Input
                                    type="number"
                                    min={0}
                                    step="0.01"
                                    value={price}
                                    onChange={(e) => setPrice(e.target.value)}
                                    required={chosenPlan === String(entered?.id)}
                                />
                            </Label>
                        )}
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="guest_name">Guest name</Label>
                            <Input
                                id="guest_name"
                                value={guestName}
                                onChange={(e) => setGuestName(e.target.value)}
                                required
                            />
                        </div>
                        {mode === 'migrated' && (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="old_folio">Bring in old folio</Label>
                                    <select
                                        id="old_folio"
                                        className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                        value={oldFolio}
                                        onChange={(e) =>
                                            setOldFolio(e.target.value as 'one_amount' | 'copy_line_by_line')
                                        }
                                    >
                                        <option value="one_amount">One amount</option>
                                        <option value="copy_line_by_line">Copy line by line</option>
                                    </select>
                                </div>
                                {oldFolio === 'one_amount' && (
                                    <div className="grid grid-cols-2 gap-2">
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="opening_amount">Opening amount</Label>
                                            <Input
                                                id="opening_amount"
                                                value={openingAmount}
                                                onChange={(e) => setOpeningAmount(e.target.value)}
                                                placeholder="0.00"
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="legacy_number">Old folio no.</Label>
                                            <Input
                                                id="legacy_number"
                                                value={legacyNumber}
                                                onChange={(e) => setLegacyNumber(e.target.value)}
                                                placeholder="F1203"
                                            />
                                        </div>
                                    </div>
                                )}
                            </>
                        )}
                        <div className="flex flex-col gap-1.5 sm:col-span-2">
                            <Label htmlFor="reason">Reason</Label>
                            <Input id="reason" value={reason} onChange={(e) => setReason(e.target.value)} required />
                        </div>
                        <div className="flex justify-end sm:col-span-2">
                            <Button type="submit" loading={submitting}>
                                Save {mode} stay
                            </Button>
                        </div>
                    </CardContent>
                </Card>
            </form>
        </AppLayout>
    );
}
