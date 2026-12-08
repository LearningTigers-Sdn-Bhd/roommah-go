import { useState, type FormEvent } from 'react';

import { BookingLineGuests, type Guest } from '@/components/pms/company-portal/booking-line-guests';
import { BookingLineOffers, type Offer } from '@/components/pms/company-portal/booking-line-offers';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { jsonRequest } from '@/lib/json-request';
import type { EnumOption } from '@/types/pms';

export type Plan = { id: number; name: string };
export type BookingLine = {
    rate_plan_id: number;
    unit_type_id: number;
    adults: number;
    child_ages: number[];
    rooms: number;
    guests: Guest[];
};

export function BookingLineForm({
    plans,
    base,
    arrival,
    departure,
    previous,
    currency,
    identityTypes,
    onAdd,
}: {
    plans: Plan[];
    base: string;
    arrival: string;
    departure: string;
    previous: BookingLine[];
    currency: string;
    identityTypes: EnumOption[];
    onAdd: (line: BookingLine, offer: Offer) => void;
}) {
    const [plan, setPlan] = useState<number | null>(null);
    const [adults, setAdults] = useState(1);
    const [rooms, setRooms] = useState(1);
    const [ages, setAges] = useState('');
    const [guests, setGuests] = useState<Guest[]>([{ name: '', email: '', nationality_code: '' }]);
    const [offers, setOffers] = useState<Offer[]>([]);
    const [selected, setSelected] = useState<number | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const clearOffers = () => {
        setOffers([]);
        setSelected(null);
    };
    const values = () => ({
        rate_plan_id: plan ?? 0,
        unit_type_id: selected ?? 0,
        adults,
        child_ages: ages.trim() === '' ? [] : ages.split(',').map((age) => Number(age.trim())),
        rooms,
        guests,
    });
    const choices = plans.map((p) => ({ value: p.id, label: p.name }));
    const selectedOffer = offers.find((o) => o.unit_type_id === selected);

    async function quote(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (plan === null || !arrival || !departure) {
            setError('Choose both dates and a rate plan.');
            return;
        }
        const line = values();
        if (line.child_ages.some((age) => !Number.isInteger(age) || age < 0 || age > 17)) {
            setError('Enter children’s ages from 0 to 17, separated by commas.');
            return;
        }
        setBusy(true);
        setError('');
        clearOffers();
        try {
            const data = await jsonRequest<{ offers: Offer[] }>(base + '/bookings/offers', 'POST', {
                ...line,
                guests: undefined,
                arrival_date: arrival,
                departure_date: departure,
                previous: previous.map(({ unit_type_id, rooms }) => ({ unit_type_id, rooms })),
            });
            setOffers(data.offers);
            if (!data.offers.length) setError('This rate plan has no units for these dates.');
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Offers could not be loaded.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <form onSubmit={quote} className="flex flex-col gap-4 rounded-lg border bg-card p-4">
            <h2 className="font-semibold">Add units</h2>
            <fieldset disabled={busy} className="flex flex-col gap-4">
                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="flex flex-col gap-1 text-sm">
                        <span id="portal-rate-plan">Rate plan</span>
                        <Select
                            name="rate_plan_id"
                            items={choices}
                            value={plan}
                            onValueChange={(value) => {
                                setPlan(value);
                                clearOffers();
                            }}
                        >
                            <SelectTrigger aria-labelledby="portal-rate-plan">
                                <SelectValue placeholder="Choose a rate plan" />
                            </SelectTrigger>
                            <SelectPopup>
                                {choices.map((item) => (
                                    <SelectItem key={item.value} value={item.value}>
                                        {item.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                    </div>
                    <label className="flex flex-col gap-1 text-sm">
                        Adults per unit
                        <Input
                            type="number"
                            min={1}
                            max={50}
                            value={adults}
                            onChange={(e) => {
                                setAdults(e.target.valueAsNumber || 1);
                                clearOffers();
                            }}
                        />
                    </label>
                    <label className="flex flex-col gap-1 text-sm">
                        Children’s ages per unit
                        <Input
                            value={ages}
                            placeholder="For example, 4, 8"
                            onChange={(e) => {
                                setAges(e.target.value);
                                clearOffers();
                            }}
                        />
                    </label>
                    <label className="flex flex-col gap-1 text-sm">
                        Number of units
                        <Input
                            type="number"
                            min={1}
                            max={99}
                            value={rooms}
                            onChange={(e) => {
                                const count = Math.max(1, Math.min(99, e.target.valueAsNumber || 1));
                                setRooms(count);
                                setGuests(
                                    Array.from(
                                        { length: count },
                                        (_, index) => guests[index] ?? { name: '', email: '', nationality_code: '' },
                                    ),
                                );
                                clearOffers();
                            }}
                        />
                    </label>
                </div>
                <BookingLineGuests guests={guests} identityTypes={identityTypes} onChange={setGuests} />
            </fieldset>
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
            <div className="flex flex-wrap items-end gap-3">
                <Button type="submit" variant="outline" loading={busy}>
                    Find available units
                </Button>
                <BookingLineOffers offers={offers} currency={currency} selected={selected} onSelect={setSelected} />
                {selectedOffer && (
                    <Button
                        type="button"
                        onClick={() => {
                            onAdd(values(), selectedOffer);
                            clearOffers();
                        }}
                    >
                        Add to booking
                    </Button>
                )}
            </div>
            {offers
                .filter((o) => o.reason)
                .map((o) => (
                    <p key={o.unit_type_id} className="text-sm text-muted-foreground">
                        {o.name}. {o.reason}
                    </p>
                ))}
        </form>
    );
}
