import { useForm } from '@inertiajs/react';
import { CrewFields } from './crew-fields';
import {
    FormErrors,
    numeric,
    SaveTransport,
    selectOptions,
    TransportInput,
    TransportSelect,
    TransportToggle,
} from './fields';
import type { CrewMember, Departure, Direction, Fare, Option, Vehicle } from '@/types/transport';

export function DepartureEditor({
    url,
    departure,
    directions,
    fares,
    vehicles,
    crew,
    close,
}: {
    url: string;
    departure?: Departure;
    directions: Option[];
    fares: Fare[];
    vehicles: Vehicle[];
    crew: CrewMember[];
    close: () => void;
}) {
    const form = useForm({
        direction: departure?.direction ?? (directions[0]?.value as Direction),
        leaves_at: departure?.leaves_at ?? '',
        arrives_at: departure?.arrives_at ?? '',
        pickup_point: departure?.pickup_point ?? '',
        seats: departure?.seats ?? null,
        charge_item_id: departure?.charge_item_id ?? null,
        default_vehicle_id: departure?.default_vehicle_id ?? null,
        active: departure?.active ?? true,
        crew: { in_charge_id: departure?.in_charge_id ?? null, assistant_ids: departure?.assistant_ids ?? [] },
    });
    const { data, setData } = form;
    const fareOptions = selectOptions(
        fares.filter(
            (fare) =>
                fare.id === data.charge_item_id ||
                (fare.charging_unit === 'per_guest' && !fare.auto_add && fare.amount !== null),
        ),
        data.charge_item_id,
    );
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.submit(departure ? 'put' : 'post', url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                <TransportSelect
                    label="Direction"
                    name="direction"
                    items={directions}
                    value={data.direction}
                    disabled={!!departure && departure.legs + departure.runs > 0}
                    change={(value) => setData('direction', value as Direction)}
                />
                <TransportInput
                    label="Leaves"
                    name="leaves_at"
                    type="time"
                    value={data.leaves_at}
                    required
                    onChange={(event) => setData('leaves_at', event.target.value)}
                />
                <TransportInput
                    label="Arrives"
                    name="arrives_at"
                    type="time"
                    value={data.arrives_at}
                    required
                    onChange={(event) => setData('arrives_at', event.target.value)}
                />
                <TransportInput
                    label="Pick-up point"
                    name="pickup_point"
                    value={data.pickup_point}
                    maxLength={150}
                    onChange={(event) => setData('pickup_point', event.target.value)}
                />
                <TransportInput
                    label="Seats"
                    name="seats"
                    type="number"
                    min={1}
                    value={data.seats ?? ''}
                    onChange={(event) => setData('seats', numeric(event.target.value))}
                />
                <TransportSelect
                    label="Fare"
                    name="charge_item_id"
                    items={fareOptions}
                    empty="Use route fare"
                    value={data.charge_item_id}
                    change={(value) => setData('charge_item_id', numeric(value))}
                />
                <TransportSelect
                    label="Default boat"
                    name="default_vehicle_id"
                    items={selectOptions(vehicles, data.default_vehicle_id)}
                    empty="Use route boat"
                    value={data.default_vehicle_id}
                    change={(value) => setData('default_vehicle_id', numeric(value))}
                />
            </div>
            <CrewFields crew={crew} value={data.crew} change={(value) => setData('crew', value)} />
            {departure && (
                <TransportToggle
                    label="Available"
                    name="active"
                    checked={data.active}
                    change={(value) => setData('active', value)}
                />
            )}
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}
