import { BookingDateField } from '@/components/pms/stays/booking-date-field';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type Props = {
    dayUse: boolean;
    bedType: boolean;
    arrival: string;
    departure: string;
    fixedDeparture: boolean;
    adults: string;
    setArrival: (value: string) => void;
    setDeparture: (value: string) => void;
    setAdults: (value: string) => void;
    errors: Record<string, string>;
};

export function BookingDatesAndAdults({
    dayUse,
    bedType,
    arrival,
    departure,
    fixedDeparture,
    adults,
    setArrival,
    setDeparture,
    setAdults,
    errors,
}: Props) {
    return (
        <div className="grid gap-4 sm:grid-cols-3">
            {!dayUse && (
                <>
                    <BookingDateField
                        name="arrival_date"
                        label="Arrival"
                        value={arrival}
                        onChange={setArrival}
                        error={errors.arrival_date}
                    />
                    <BookingDateField
                        name="departure_date"
                        label="Departure"
                        value={departure}
                        onChange={setDeparture}
                        readOnly={fixedDeparture}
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
                    value={adults}
                    onChange={(event) => setAdults(event.target.value)}
                    required
                />
                {errors.adults && <p className="text-sm text-destructive-foreground">{errors.adults}</p>}
            </div>
        </div>
    );
}
