import { useForm } from '@inertiajs/react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { EditorDialog } from './editor-dialog';
import { FormErrors, numeric, SaveTransport, selectOptions, TransportInput, TransportSelect } from './fields';
import { TransportAction } from './transport-action';
import type { ChargeType, LegSlot, RouteRow, Sailing } from '@/types/transport';

export function sailingLabel(sailing: Sailing) {
    return [sailing.leaves_at + '–' + sailing.arrives_at, sailing.place, sailing.vehicle_name]
        .filter(Boolean)
        .join(' · ');
}

function LegEditor({
    slot,
    routes,
    url,
    close,
}: {
    slot: LegSlot;
    routes: RouteRow[];
    url: string;
    close: () => void;
}) {
    const { leg } = slot;
    const form = useForm({
        charge_type: leg?.charge_type ?? (slot.charge_types[0]?.value as ChargeType),
        departure_id: leg?.departure_id ?? null,
        route_id: leg?.route_id ?? null,
        time: leg?.time ?? '',
        flight_number: leg?.flight_number ?? '',
        bags: leg?.bags ?? null,
        note: leg?.note ?? '',
    });
    const { data, setData } = form;
    const road = slot.mode === 'road';
    const scheduled = !road && data.charge_type === 'per_person';
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.put(url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <TransportSelect
                label="Trip type"
                name="charge_type"
                items={slot.charge_types}
                value={data.charge_type}
                change={(value) => setData('charge_type', value as ChargeType)}
            />
            {scheduled ? (
                <TransportSelect
                    label="Departure"
                    name="departure_id"
                    value={data.departure_id}
                    items={slot.departures.map((sailing) => ({
                        value: String(sailing.departure_id),
                        label: sailingLabel(sailing),
                        disabled: sailing.cancelled,
                    }))}
                    change={(value) => setData('departure_id', numeric(value))}
                />
            ) : (
                <TransportInput
                    label={road ? 'Pick-up time' : 'Boat time'}
                    name="time"
                    type="time"
                    value={data.time}
                    required
                    onChange={(event) => setData('time', event.target.value)}
                />
            )}
            {(road || data.charge_type === 'private') && (
                <TransportSelect
                    label="Route"
                    name="route_id"
                    value={data.route_id}
                    items={selectOptions(routes, data.route_id)}
                    empty={road ? undefined : 'No route selected'}
                    change={(value) => setData('route_id', numeric(value))}
                />
            )}
            {road && (
                <div className="grid gap-3 sm:grid-cols-2">
                    <TransportInput
                        label="Flight number"
                        name="flight_number"
                        value={data.flight_number}
                        maxLength={10}
                        onChange={(event) => setData('flight_number', event.target.value)}
                    />
                    <TransportInput
                        label="Bags"
                        name="bags"
                        type="number"
                        min={0}
                        max={99}
                        value={data.bags ?? ''}
                        onChange={(event) => setData('bags', numeric(event.target.value))}
                    />
                </div>
            )}
            <TransportInput
                label="Note"
                name="note"
                value={data.note}
                maxLength={255}
                onChange={(event) => setData('note', event.target.value)}
            />
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}

export function StayLeg({ slot, routes, stayUrl }: { slot: LegSlot; routes: RouteRow[]; stayUrl: string }) {
    const { leg } = slot;
    const url = stayUrl + '/transport/' + slot.mode + '/' + slot.direction;
    const modeRoutes = routes.filter((route) => route.mode === slot.mode);
    const route = modeRoutes.find((item) => item.id === leg?.route_id);
    const sailing = slot.assigned;
    const charge = slot.charge_types.find((item) => item.value === leg?.charge_type)?.label;
    const price =
        leg?.charge_type === 'private'
            ? route?.private_fare
            : leg?.charge_type === 'per_person'
              ? route?.per_person_fare
              : undefined;
    return (
        <Card>
            <CardHeader>
                <CardTitle>{slot.label}</CardTitle>
                <CardDescription className="tabular-nums">{slot.date}</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
                <div className="flex flex-col gap-1 text-sm tabular-nums">
                    <p className="font-medium">{charge ?? 'Trip not set'}</p>
                    <p>
                        {sailing
                            ? sailingLabel(sailing)
                            : [slot.route_name, leg?.time, price].filter(Boolean).join(' · ')}
                    </p>
                    {leg?.flight_number && (
                        <p>
                            Flight {leg.flight_number}
                            {leg.bags === null ? '' : ' · ' + leg.bags + ' bags'}
                        </p>
                    )}
                    {leg?.note && <p className="wrap-anywhere">{leg.note}</p>}
                </div>
                {slot.editable && (
                    <div className="flex flex-wrap items-start gap-2">
                        <EditorDialog
                            label={leg ? 'Edit trip' : 'Set trip'}
                            title={slot.label}
                            sheet={slot.mode === 'road'}
                        >
                            {(close) => <LegEditor url={url} slot={slot} routes={modeRoutes} close={close} />}
                        </EditorDialog>
                        {leg && (
                            <TransportAction
                                method="delete"
                                url={url}
                                label="Clear trip"
                                confirm={'Clear ' + slot.label.toLowerCase() + '?'}
                            />
                        )}
                    </div>
                )}
            </CardContent>
        </Card>
    );
}
