import { useForm } from '@inertiajs/react';
import { EditorDialog } from './editor-dialog';
import { FormErrors, numeric, SaveTransport, selectOptions, TransportInput, TransportSelect } from './fields';
import { sailingLabel } from './stay-leg';
import type { Direction, DispatchProps, LegRow, Sailing } from '@/types/transport';

function MoveEditor({
    board,
    sailings,
    ids,
    direction,
    close,
}: {
    board: DispatchProps;
    sailings: Sailing[];
    ids: number[];
    direction: Direction;
    close: () => void;
}) {
    const form = useForm({
        date: board.date,
        leg_ids: ids,
        run_id: null as number | null,
        departure_id: null as number | null,
    });
    const options = sailings.filter(
        (sailing) => !sailing.cancelled && !sailing.route_archived && sailing.direction === direction,
    );
    const selected = options.find((sailing) =>
        form.data.run_id !== null
            ? sailing.run_id === form.data.run_id
            : sailing.run_id === null && sailing.departure_id === form.data.departure_id,
    );
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.post(board.base + '/boats/trips/move', { preserveScroll: true, onSuccess: close });
            }}
        >
            <TransportSelect
                label="Destination sailing"
                name="sailing"
                value={selected?.key ?? null}
                items={options.map((sailing) => ({ value: sailing.key, label: sailingLabel(sailing) }))}
                change={(key) => {
                    const sailing = options.find((item) => item.key === key);
                    form.setData({
                        ...form.data,
                        run_id: sailing?.run_id ?? null,
                        departure_id: sailing?.departure_id ?? null,
                    });
                }}
            />
            <FormErrors errors={form.errors} />
            {selected && (
                <div>
                    <SaveTransport processing={form.processing} label="Move guests" />
                </div>
            )}
        </form>
    );
}

export function MoveBoatGuests({
    board,
    legs,
    sailings,
    onSuccess,
}: {
    board: DispatchProps;
    legs: LegRow[];
    sailings: Sailing[];
    onSuccess: () => void;
}) {
    const direction = legs[0]?.direction;
    if (
        !board.canDispatch ||
        !direction ||
        legs.some((leg) => leg.direction !== direction || leg.charge_type !== 'per_person')
    ) {
        return null;
    }
    return (
        <EditorDialog label="Move selected guests">
            {(close) => (
                <MoveEditor
                    board={board}
                    sailings={sailings}
                    ids={legs.map((leg) => leg.id)}
                    direction={direction}
                    close={() => {
                        close();
                        onSuccess();
                    }}
                />
            )}
        </EditorDialog>
    );
}

function VanEditor({ board, legs, close }: { board: DispatchProps; legs: LegRow[]; close: () => void }) {
    const first = legs[0];
    const form = useForm({
        leg_ids: legs.map((leg) => leg.id),
        vehicle_id: first?.vehicle_id ?? null,
        driver_id: first?.driver_id ?? null,
        time: '',
    });
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.put(board.base + '/transfers/run?date=' + board.date, { preserveScroll: true, onSuccess: close });
            }}
        >
            <TransportSelect
                label="Van"
                name="vehicle_id"
                items={selectOptions(board.vehicles ?? [], form.data.vehicle_id)}
                value={form.data.vehicle_id}
                empty="No van"
                change={(value) => form.setData('vehicle_id', numeric(value))}
            />
            <TransportSelect
                label="Driver"
                name="driver_id"
                items={selectOptions(board.crew ?? [], form.data.driver_id)}
                value={form.data.driver_id}
                empty="No driver"
                change={(value) => form.setData('driver_id', numeric(value))}
            />
            <TransportInput
                label="New pick-up time"
                name="time"
                type="time"
                value={form.data.time}
                onChange={(event) => form.setData('time', event.target.value)}
            />
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} label="Assign transfers" />
            </div>
        </form>
    );
}

export function PutOnVan({ board, legs, onSuccess }: { board: DispatchProps; legs: LegRow[]; onSuccess: () => void }) {
    if (!board.canDispatch || legs.length === 0) {
        return null;
    }
    return (
        <EditorDialog label="Put on a van">
            {(close) => (
                <VanEditor
                    board={board}
                    legs={legs}
                    close={() => {
                        close();
                        onSuccess();
                    }}
                />
            )}
        </EditorDialog>
    );
}
