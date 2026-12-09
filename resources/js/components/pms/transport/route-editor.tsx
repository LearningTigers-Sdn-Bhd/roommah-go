import { useForm } from '@inertiajs/react';
import {
    FormErrors,
    numeric,
    SaveTransport,
    selectOptions,
    TransportInput,
    TransportSelect,
    TransportToggle,
} from './fields';
import type { Fare, Mode, Option, Route, Vehicle } from '@/types/transport';

export function RouteEditor({
    url,
    route,
    modes,
    fares,
    vehicles,
    close,
}: {
    url: string;
    route?: Route;
    modes: Option[];
    fares: Fare[];
    vehicles: Vehicle[];
    close?: () => void;
}) {
    const form = useForm({
        mode: route?.mode ?? (modes[0]?.value as Mode),
        name: route?.name ?? '',
        place: route?.place ?? '',
        minutes: route?.minutes ?? null,
        seats: route?.seats ?? null,
        per_person_charge_item_id: route?.per_person_charge_item_id ?? null,
        private_charge_item_id: route?.private_charge_item_id ?? null,
        default_vehicle_id: route?.default_vehicle_id ?? null,
        active: route?.active ?? true,
    });
    const { data, setData } = form;
    const fareOptions = (unit: Fare['charging_unit'], current: number | null) =>
        selectOptions(
            fares.filter(
                (fare) =>
                    fare.id === current || (fare.charging_unit === unit && !fare.auto_add && fare.amount !== null),
            ),
            current,
        );
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.submit(route ? 'put' : 'post', url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                <TransportSelect
                    label="Mode"
                    name="mode"
                    items={modes}
                    value={data.mode}
                    disabled={!!route}
                    change={(value) => setData({ ...data, mode: value as Mode, default_vehicle_id: null })}
                />
                <TransportInput
                    label="Route name"
                    name="name"
                    value={data.name}
                    required
                    maxLength={60}
                    onChange={(event) => setData('name', event.target.value)}
                />
                <TransportInput
                    label="Pick-up and drop-off at"
                    name="place"
                    value={data.place}
                    required
                    maxLength={120}
                    onChange={(event) => setData('place', event.target.value)}
                />
                <TransportInput
                    label="Duration (minutes)"
                    name="minutes"
                    type="number"
                    min={1}
                    max={1440}
                    value={data.minutes ?? ''}
                    onChange={(event) => setData('minutes', numeric(event.target.value))}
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
                    label="Default vehicle"
                    name="default_vehicle_id"
                    empty="No default"
                    items={selectOptions(
                        vehicles.filter((vehicle) => vehicle.mode === data.mode),
                        data.default_vehicle_id,
                    )}
                    value={data.default_vehicle_id}
                    change={(value) => setData('default_vehicle_id', numeric(value))}
                />
                <TransportSelect
                    label="Per person fare"
                    name="per_person_charge_item_id"
                    empty="No fare"
                    items={fareOptions('per_guest', data.per_person_charge_item_id)}
                    value={data.per_person_charge_item_id}
                    change={(value) => setData('per_person_charge_item_id', numeric(value))}
                />
                <TransportSelect
                    label="Private fare"
                    name="private_charge_item_id"
                    empty="No fare"
                    items={fareOptions('per_item', data.private_charge_item_id)}
                    value={data.private_charge_item_id}
                    change={(value) => setData('private_charge_item_id', numeric(value))}
                />
            </div>
            {route && (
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
