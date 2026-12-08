import { dayUsePlanOptions } from '@/components/pms/stays/day-use-plan-options';
import { useEffect, useState } from 'react';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { BookingSelect } from '@/components/pms/stays/booking-select';
import type { RatePlanSummary, UnitSummary } from '@/types/pms';

type Option = { value: string; label: string };
type Offer = { hours: number; amount: string };
type Preview = { offers?: Offer[]; units?: UnitSummary[]; error?: string; restricted?: boolean };

export function DayUseFields({
    url,
    unitType,
    plans,
    arrival,
    currency,
    errors,
    businessDate,
    walkInStatuses,
    paymentMethods,
    canOverrideRates,
}: {
    url: string;
    unitType: string;
    plans: RatePlanSummary[];
    arrival: string;
    currency: string;
    errors: Record<string, string>;
    businessDate: string;
    walkInStatuses: Option[];
    paymentMethods: Option[];
    canOverrideRates: boolean;
}) {
    const { entered, choices } = dayUsePlanOptions(plans, unitType);
    const options = choices.map((plan) => ({ label: plan.name, value: String(plan.id) }));
    const [walkIn, setWalkIn] = useState('');
    const [actualEnd, setActualEnd] = useState('');
    const ended = walkIn === 'checked_out';
    const [plan, setPlan] = useState(options[0]?.value ?? '');
    const [day, setDay] = useState(arrival);
    const [start, setStart] = useState('10:00');
    const [hours, setHours] = useState('');
    const [unit, setUnit] = useState('');
    const [preview, setPreview] = useState<Preview>({});
    const manual = plan === String(entered?.id);
    const [restrictionOverride, setRestrictionOverride] = useState(false);
    const [override, setOverride] = useState(false);

    useEffect(() => {
        if (!url || !unitType || !plan || !day || !start) return;
        const controller = new AbortController();
        const params = new URLSearchParams({
            unit_type_id: unitType,
            rate_plan_id: plan,
            date: day,
            start_time: start,
            hours,
            walk_in: String(Boolean(walkIn)),
            override_stop_sell: String(restrictionOverride),
            end_time: ended ? actualEnd : '',
        });
        fetch(`${url}?${params}`, { signal: controller.signal, headers: { Accept: 'application/json' } })
            .then((response) => {
                if (!response.ok) throw new Error('Could not check day-use availability.');
                return response.json() as Promise<Preview>;
            })
            .then(setPreview)
            .catch((error: Error) => {
                if (!controller.signal.aborted) setPreview({ error: error.message });
            });
        return () => controller.abort();
    }, [url, unitType, plan, day, start, hours, walkIn, ended, actualEnd, restrictionOverride]);

    function resetHours() {
        setHours('');
        setUnit('');
        setPreview({});
    }

    return (
        <div className="grid gap-4 sm:grid-cols-2">
            {walkInStatuses.length > 0 && (
                <BookingSelect
                    name="walk_in_status"
                    label="Guest status"
                    options={[{ value: '', label: 'Booking' }, ...walkInStatuses]}
                    value={walkIn}
                    error={errors.walk_in_status}
                    onChange={(value) => {
                        setWalkIn(value);
                        if (value) setDay(businessDate);
                        resetHours();
                    }}
                />
            )}
            <div className="grid gap-1.5">
                <Label htmlFor="arrival_date">Date</Label>
                <Input
                    id="arrival_date"
                    name="arrival_date"
                    type="date"
                    required
                    readOnly={Boolean(walkIn)}
                    value={day}
                    onChange={(event) => {
                        setDay(event.target.value);
                        resetHours();
                    }}
                />
                {errors.arrival_date && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {errors.arrival_date}
                    </p>
                )}
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor="start_time">Start</Label>
                <Input
                    id="start_time"
                    name="start_time"
                    type="time"
                    step={walkIn ? 60 : 1800}
                    required
                    value={start}
                    onChange={(event) => {
                        setStart(event.target.value);
                        resetHours();
                    }}
                />
                {errors.start_time && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {errors.start_time}
                    </p>
                )}
            </div>
            <BookingSelect
                name="rate_plan_id"
                label="Rate plan"
                options={options}
                value={plan}
                error={errors.rate_plan_id}
                onChange={(value) => {
                    setPlan(value);
                    setOverride(false);
                    resetHours();
                }}
            />
            {ended ? (
                <Label className="grid gap-1.5">
                    Actual end
                    <Input
                        type="time"
                        name="end_time"
                        value={actualEnd}
                        required
                        onChange={(event) => {
                            setActualEnd(event.target.value);
                            setUnit('');
                        }}
                    />
                    {errors.end_time && (
                        <span role="alert" className="text-sm text-destructive-foreground">
                            {errors.end_time}
                        </span>
                    )}
                </Label>
            ) : manual ? (
                <div className="grid gap-1.5">
                    <Label htmlFor="hours">Hours</Label>
                    <Input
                        id="hours"
                        name="hours"
                        type="number"
                        min={1}
                        max={23}
                        required
                        value={hours}
                        onChange={(event) => {
                            setHours(event.target.value);
                            setUnit('');
                        }}
                    />
                </div>
            ) : (
                <BookingSelect
                    name="hours"
                    label="Hours"
                    options={(preview.offers ?? []).map((offer) => ({
                        value: String(offer.hours),
                        label: `${offer.hours} h · ${currency} ${offer.amount}`,
                    }))}
                    value={hours}
                    onChange={(value) => {
                        setHours(value);
                        setUnit('');
                    }}
                />
            )}
            <BookingSelect
                name="unit_id"
                label="Unit"
                options={(preview.units ?? []).map((option) => ({
                    value: String(option.id),
                    label: option.name,
                }))}
                value={unit}
                onChange={setUnit}
                error={errors.unit_id}
            />
            {!manual && plan && (
                <Label className="self-center">
                    <input type="checkbox" checked={override} onChange={(event) => setOverride(event.target.checked)} />
                    Override price
                </Label>
            )}
            {(manual || override) && (
                <>
                    <div className="grid gap-1.5">
                        <Label htmlFor="override_total">Price ({currency})</Label>
                        <Input id="override_total" name="override_total" type="number" min={0} step="0.01" required />
                        {errors.override_total && (
                            <p role="alert" className="text-sm text-destructive-foreground">
                                {errors.override_total}
                            </p>
                        )}
                    </div>
                    <div className="grid gap-1.5">
                        <Label htmlFor="override_reason">Price reason</Label>
                        <Input id="override_reason" name="override_reason" maxLength={500} />
                    </div>
                </>
            )}
            {ended && (
                <>
                    <BookingSelect
                        name="payment_method_id"
                        label="Payment method"
                        options={[{ value: '', label: 'Cash' }, ...paymentMethods]}
                        error={errors.payment_method_id}
                    />
                    <Label className="grid gap-1.5">
                        Payment reference
                        <Input name="payment_reference" maxLength={255} />
                        {errors.payment_reference && (
                            <span role="alert" className="text-sm text-destructive-foreground">
                                {errors.payment_reference}
                            </span>
                        )}
                    </Label>
                    <p className="text-sm text-muted-foreground">Save records full payment and checks out the guest.</p>
                </>
            )}
            {canOverrideRates && !manual && (preview.restricted || restrictionOverride) && (
                <div className="grid gap-1.5">
                    <Label>
                        <input
                            type="checkbox"
                            checked={restrictionOverride}
                            onChange={(event) => {
                                setRestrictionOverride(event.target.checked);
                                resetHours();
                            }}
                        />
                        Override stop sell
                    </Label>
                    {restrictionOverride && (
                        <Label className="grid gap-1.5">
                            Restriction override reason
                            <Input name="restriction_override_reason" required maxLength={500} />
                        </Label>
                    )}
                </div>
            )}
            {preview.error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {preview.error}
                </p>
            )}
            {!preview.error && (hours || actualEnd) && preview.units?.length === 0 && (
                <p className="text-sm text-muted-foreground">No units are free for these hours.</p>
            )}
            {!preview.error && !manual && preview.offers?.length === 0 && (
                <p className="text-sm text-muted-foreground">No hours are priced for this start.</p>
            )}
        </div>
    );
}
