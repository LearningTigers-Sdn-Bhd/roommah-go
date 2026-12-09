import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { ChargeToOption, FacilityOption } from './types';

export type BookingFormState = {
    facility_id: number;
    booking_date: string;
    starts_at: string;
    ends_at: string;
    adults: number;
    children: number;
    private: boolean;
    unit_amount: string;
    charge_to: string;
    notes: string;
};

type Props = {
    data: BookingFormState;
    setData: (patch: Partial<BookingFormState>) => void;
    selected: FacilityOption | undefined;
    facilities: FacilityOption[];
    chargeToOptions: ChargeToOption[];
    currency: string;
    isEditing: boolean;
    onPickFacility: (id: number) => void;
};

export function FacilityBookingFields({
    data,
    setData,
    selected,
    facilities,
    chargeToOptions,
    currency,
    isEditing,
    onPickFacility,
}: Props) {
    const facilityItems = facilities.map((f) => ({
        value: String(f.id),
        label: `${f.kind === 'activity' ? 'Activity' : 'Facility'} · ${f.name}`,
    }));
    const sessionItems = (selected?.sessions ?? []).map((s) => ({
        value: `${s.starts_at}-${s.ends_at}`,
        label: `${s.starts_at}–${s.ends_at}`,
    }));

    return (
        <>
            <div className="flex flex-col gap-1.5">
                <Label htmlFor="bk-fac">Activity or facility</Label>
                <Select
                    name="facility_id"
                    items={facilityItems}
                    value={String(data.facility_id)}
                    disabled={isEditing}
                    onValueChange={(v) => v && onPickFacility(Number(v))}
                >
                    <SelectTrigger id="bk-fac">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {facilityItems.map((o) => (
                            <SelectItem key={o.value} value={o.value}>
                                {o.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <div className="flex flex-col gap-1.5">
                <Label htmlFor="bk-date">Date</Label>
                <Input
                    id="bk-date"
                    type="date"
                    value={data.booking_date}
                    onChange={(e) => setData({ booking_date: e.target.value })}
                    required
                />
            </div>
            {sessionItems.length > 0 ? (
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="bk-sess">Session</Label>
                    <Select
                        name="session"
                        items={sessionItems}
                        value={`${data.starts_at}-${data.ends_at}`}
                        onValueChange={(v) => {
                            if (!v) return;
                            const [starts_at, ends_at] = v.split('-');
                            setData({ starts_at, ends_at });
                        }}
                    >
                        <SelectTrigger id="bk-sess">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {sessionItems.map((o) => (
                                <SelectItem key={o.value} value={o.value}>
                                    {o.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
            ) : (
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="bk-from">From (HH:MM)</Label>
                        <Input
                            id="bk-from"
                            value={data.starts_at}
                            onChange={(e) => setData({ starts_at: e.target.value })}
                            required
                        />
                    </div>
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="bk-to">To (HH:MM)</Label>
                        <Input
                            id="bk-to"
                            value={data.ends_at}
                            onChange={(e) => setData({ ends_at: e.target.value })}
                            required
                        />
                    </div>
                </div>
            )}
            {selected?.booked_by === 'person' ? (
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="bk-adults">Adults</Label>
                        <Input
                            id="bk-adults"
                            type="number"
                            min={0}
                            value={data.adults}
                            onChange={(e) => setData({ adults: Number(e.target.value) })}
                        />
                    </div>
                    <div className="flex flex-col gap-1.5">
                        <Label htmlFor="bk-children">Children</Label>
                        <Input
                            id="bk-children"
                            type="number"
                            min={0}
                            value={data.children}
                            onChange={(e) => setData({ children: Number(e.target.value) })}
                        />
                    </div>
                </div>
            ) : (
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="bk-qty">Quantity (items)</Label>
                    <Input
                        id="bk-qty"
                        type="number"
                        min={1}
                        value={data.adults}
                        onChange={(e) => setData({ adults: Number(e.target.value) })}
                    />
                </div>
            )}
            {selected?.private_price != null && (
                <Label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={data.private}
                        onChange={(e) => {
                            const priv = e.target.checked;
                            setData({
                                private: priv,
                                unit_amount: (priv ? selected.private_price : selected.list_price) ?? '',
                            });
                        }}
                    />
                    Private booking ({currency} {selected.private_price} for the whole slot)
                </Label>
            )}
            {selected?.list_price != null && (
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="bk-price">
                        Price ({currency}, {data.private ? 'Per booking' : selected.rate_label})
                    </Label>
                    <Input
                        id="bk-price"
                        type="number"
                        step="0.01"
                        min="0"
                        value={data.unit_amount}
                        onChange={(e) => setData({ unit_amount: e.target.value })}
                    />
                </div>
            )}
            {chargeToOptions.length > 0 && (
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="bk-charge-to">Charge to</Label>
                    <Select
                        name="charge_to"
                        items={chargeToOptions}
                        value={data.charge_to}
                        onValueChange={(v) => v != null && setData({ charge_to: v })}
                    >
                        <SelectTrigger id="bk-charge-to">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {chargeToOptions.map((o) => (
                                <SelectItem key={o.value} value={o.value}>
                                    {o.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
            )}
            <div className="flex flex-col gap-1.5">
                <Label htmlFor="bk-notes">Notes (optional)</Label>
                <Input
                    id="bk-notes"
                    value={data.notes}
                    onChange={(e) => setData({ notes: e.target.value })}
                    placeholder="e.g. Stage on the left"
                />
            </div>
        </>
    );
}
