import { useForm } from '@inertiajs/react';
import { CrewFields, crewSelection } from './crew-fields';
import { EditorDialog } from './editor-dialog';
import { FormErrors, numeric, SaveTransport, selectOptions, TransportInput, TransportSelect } from './fields';
import { TransportAction } from './transport-action';
import type { Direction, DispatchProps, Sailing } from '@/types/transport';

function SailingEditor({
    board,
    sailing,
    add,
    close,
}: {
    board: DispatchProps;
    sailing?: Sailing;
    add?: boolean;
    close: () => void;
}) {
    const extra = sailing?.extra ?? !sailing;
    const form = useForm({
        date: board.date,
        run_id: add ? null : (sailing?.run_id ?? null),
        departure_id: sailing?.departure_id ?? null,
        direction: sailing?.direction ?? (board.directions[0]?.value as Direction),
        leaves_at: !add && (extra || sailing?.changed) ? (sailing?.leaves_at ?? '') : '',
        arrives_at: !add && (extra || sailing?.changed) ? (sailing?.arrives_at ?? '') : '',
        pickup_point: extra ? (sailing?.place ?? '') : '',
        vehicle_id: add ? null : (sailing?.vehicle_id ?? null),
        crew: crewSelection(add ? [] : sailing?.crew),
    });
    const { data, setData } = form;
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.submit(add ? 'post' : 'put', board.base + '/boats/sailings', {
                    preserveScroll: true,
                    onSuccess: close,
                });
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                {!sailing && (
                    <TransportSelect
                        label="Direction"
                        name="direction"
                        items={board.directions}
                        value={data.direction}
                        change={(value) => setData('direction', value as Direction)}
                    />
                )}
                <TransportInput
                    label="Leaves"
                    name="leaves_at"
                    type="time"
                    value={data.leaves_at}
                    required={extra}
                    onChange={(event) => setData('leaves_at', event.target.value)}
                />
                <TransportInput
                    label="Arrives"
                    name="arrives_at"
                    type="time"
                    value={data.arrives_at}
                    required={extra}
                    onChange={(event) => setData('arrives_at', event.target.value)}
                />
                {!extra && (
                    <p className="col-span-full text-sm text-muted-foreground">
                        Leave times blank to use the timetable.
                    </p>
                )}
                {extra && (
                    <TransportInput
                        label="Pick-up point"
                        name="pickup_point"
                        value={data.pickup_point}
                        maxLength={150}
                        onChange={(event) => setData('pickup_point', event.target.value)}
                    />
                )}
                <TransportSelect
                    label="Boat"
                    name="vehicle_id"
                    items={selectOptions(board.vehicles ?? [], data.vehicle_id)}
                    value={data.vehicle_id}
                    empty="No boat"
                    change={(value) => setData('vehicle_id', numeric(value))}
                />
            </div>
            <CrewFields crew={board.crew ?? []} value={data.crew} change={(value) => setData('crew', value)} />
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}

export function AddExtraTrip({ board }: { board: DispatchProps }) {
    return (
        <EditorDialog label="Add extra trip" sheet>
            {(close) => <SailingEditor board={board} close={close} add />}
        </EditorDialog>
    );
}

export function SailingActions({ board, sailing }: { board: DispatchProps; sailing: Sailing }) {
    const url = board.base + '/boats';
    const departure = url + '/departures/' + sailing.departure_id;
    if (!board.canDispatch) {
        return null;
    }
    return (
        <div className="flex flex-wrap items-start gap-2">
            {!sailing.cancelled && (
                <EditorDialog label="Edit sailing" sheet>
                    {(close) => <SailingEditor board={board} sailing={sailing} close={close} />}
                </EditorDialog>
            )}
            {sailing.main && sailing.departure_id !== null && (
                <>
                    {!sailing.cancelled && (
                        <EditorDialog label="Add boat" sheet>
                            {(close) => <SailingEditor board={board} sailing={sailing} close={close} add />}
                        </EditorDialog>
                    )}
                    <TransportAction
                        method="put"
                        url={departure + '/cancellation'}
                        label={
                            sailing.cancelled
                                ? 'Undo cancellation'
                                : sailing.boats > 1
                                  ? 'Cancel all boats'
                                  : 'Cancel trip'
                        }
                        payload={{ date: board.date, cancelled: !sailing.cancelled }}
                        confirm={sailing.cancelled ? undefined : 'Cancel this departure for this date?'}
                    />
                    {sailing.run_id !== null && (
                        <TransportAction
                            method="post"
                            url={departure + '/reset'}
                            label="Reset to timetable"
                            payload={{ date: board.date }}
                            confirm="Reset this departure to its timetable?"
                        />
                    )}
                </>
            )}
            {!sailing.main && sailing.run_id !== null && (
                <TransportAction
                    method="delete"
                    url={url + '/sailings/' + sailing.run_id + '?date=' + board.date}
                    label={sailing.extra ? 'Delete trip' : 'Remove boat'}
                    confirm="Remove this sailing?"
                />
            )}
        </div>
    );
}
