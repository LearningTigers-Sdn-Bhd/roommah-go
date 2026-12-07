import { BookingChildAges } from '@/components/pms/stays/booking-child-ages';
import { BookingExtras } from '@/components/pms/stays/booking-extras';
import type { BookingCompanyOption } from '@/components/pms/stays/booking-company';
import type { AddOnOption } from '@/components/pms/stays/stay-add-ons';
import { Input } from '@/components/ui/input';
import type { EnumOption, RatePlanSummary, UnitTypeSummary } from '@/types/pms';

export type GroupBookingOptions = {
    unitTypes: UnitTypeSummary[];
    companies: BookingCompanyOption[];
    addOnOptions: AddOnOption[];
    ratePlans: RatePlanSummary[];
    billingModes: EnumOption[];
    today: string;
    staysUrl: string;
    storeUrl: string;
};

export function newGroupUnit(today: string) {
    return {
        unit_type_id: '',
        rate_plan_id: '',
        arrival_date: today,
        departure_date: '',
        adults: 1,
        child_ages: [] as string[],
        extras: [] as number[],
        declined_auto_add_ons: [] as number[],
        override_total: '',
        override_reason: '',
        restriction_override_reason: '',
        late_arrival_expected: false,
    };
}

export type GroupUnitDraft = ReturnType<typeof newGroupUnit>;

export function groupUnitBody(unit: GroupUnitDraft) {
    const { extras, ...fields } = unit;
    return {
        ...fields,
        add_ons: extras.map((id) => ({ charge_item_id: id })),
        unit_type_id: Number(unit.unit_type_id),
        rate_plan_id: Number(unit.rate_plan_id),
        child_ages: unit.child_ages.map(Number),
        override_total: unit.override_total || null,
    };
}

export const groupSelectClass = 'h-9 rounded-md border border-input bg-background px-2 text-sm';

export function GroupUnitFields({
    unit,
    onChange,
    options,
}: {
    unit: GroupUnitDraft;
    onChange: (unit: GroupUnitDraft) => void;
    options: GroupBookingOptions;
}) {
    const set = <K extends keyof GroupUnitDraft>(key: K, value: GroupUnitDraft[K]) =>
        onChange({ ...unit, [key]: value });

    return (
        <div className="grid gap-3 sm:grid-cols-2">
            <label className="grid gap-1.5 text-sm">
                Unit type
                <select
                    className={groupSelectClass}
                    required
                    value={unit.unit_type_id}
                    onChange={(e) => onChange({ ...unit, unit_type_id: e.target.value, rate_plan_id: '' })}
                >
                    <option value="">Select a unit type</option>
                    {options.unitTypes.map((item) => (
                        <option key={item.id} value={item.id}>
                            {item.name}
                        </option>
                    ))}
                </select>
            </label>
            <label className="grid gap-1.5 text-sm">
                Rate plan
                <select
                    className={groupSelectClass}
                    required
                    value={unit.rate_plan_id}
                    onChange={(e) => set('rate_plan_id', e.target.value)}
                >
                    <option value="">Select a rate plan</option>
                    {options.ratePlans.map((item) => (
                        <option key={item.id} value={item.id}>
                            {item.name}
                        </option>
                    ))}
                </select>
            </label>
            <label className="grid gap-1.5 text-sm">
                Arrival
                <Input
                    type="date"
                    min={options.today}
                    required
                    value={unit.arrival_date}
                    onChange={(e) => set('arrival_date', e.target.value)}
                />
            </label>
            <label className="grid gap-1.5 text-sm">
                Departure
                <Input
                    type="date"
                    min={unit.arrival_date}
                    required
                    value={unit.departure_date}
                    onChange={(e) => set('departure_date', e.target.value)}
                />
            </label>
            <label className="grid gap-1.5 text-sm">
                Adults
                <Input
                    type="number"
                    min={1}
                    required
                    value={unit.adults}
                    onChange={(e) => set('adults', Number(e.target.value))}
                />
            </label>
            <BookingChildAges ages={unit.child_ages} onChange={(ages) => set('child_ages', ages)} />
            <div className="sm:col-span-2">
                <BookingExtras
                    options={options.addOnOptions}
                    chosen={unit.extras}
                    declined={unit.declined_auto_add_ons}
                    onChange={(extras, declined) => onChange({ ...unit, extras, declined_auto_add_ons: declined })}
                />
            </div>
            <label className="grid gap-1.5 text-sm">
                Override total (optional)
                <Input
                    type="number"
                    min={0}
                    step="0.01"
                    value={unit.override_total}
                    onChange={(e) => set('override_total', e.target.value)}
                />
            </label>
            <label className="grid gap-1.5 text-sm">
                Price override reason
                <Input
                    maxLength={500}
                    value={unit.override_reason}
                    onChange={(e) => set('override_reason', e.target.value)}
                />
            </label>
            <label className="grid gap-1.5 text-sm">
                Restriction override reason
                <Input
                    maxLength={500}
                    value={unit.restriction_override_reason}
                    onChange={(e) => set('restriction_override_reason', e.target.value)}
                />
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    checked={unit.late_arrival_expected}
                    onChange={(e) => set('late_arrival_expected', e.target.checked)}
                />
                Late arrival expected
            </label>
        </div>
    );
}
