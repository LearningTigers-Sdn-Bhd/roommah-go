import { Link, useForm } from '@inertiajs/react';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { EditorDialog } from './editor-dialog';
import { FormErrors, SaveTransport, TransportInput, TransportToggle } from './fields';
import { TransportAction } from './transport-action';
import type { DispatchProps, LegRow } from '@/types/transport';

function LegNote({ url, note, close }: { url: string; note: string; close: () => void }) {
    const form = useForm({ note });
    return (
        <form
            className="flex flex-col gap-3"
            onSubmit={(event) => {
                event.preventDefault();
                form.put(url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <TransportInput
                label="Note"
                name="note"
                value={form.data.note}
                maxLength={255}
                onChange={(event) => form.setData('note', event.target.value)}
            />
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}

export function BoardLegTable({
    board,
    legs,
    selected,
    toggle,
}: {
    board: DispatchProps;
    legs: LegRow[];
    selected: number[];
    toggle: (id: number) => void;
}) {
    if (legs.length === 0) {
        return <p className="text-sm text-muted-foreground">No guests on this trip.</p>;
    }
    return (
        <Table className="tabular-nums">
            <TableHeader>
                <TableRow>
                    <TableHead>
                        <span className="sr-only">Select</span>
                    </TableHead>
                    <TableHead>Trip</TableHead>
                    <TableHead>Reservation</TableHead>
                    <TableHead>Guest</TableHead>
                    <TableHead>Pax</TableHead>
                    <TableHead>Note</TableHead>
                    <TableHead>
                        <span className="sr-only">Actions</span>
                    </TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {legs.map((leg) => {
                    const url = board.base + '/transport/legs/' + leg.id;
                    const direction = board.directions.find((item) => item.value === leg.direction)?.label;
                    return (
                        <TableRow key={leg.id}>
                            <TableCell>
                                <TransportToggle
                                    label=""
                                    ariaLabel={'Select trip for ' + leg.reference}
                                    name={'leg-' + leg.id}
                                    checked={selected.includes(leg.id)}
                                    change={() => toggle(leg.id)}
                                />
                            </TableCell>
                            <TableCell>
                                <div className="flex flex-col gap-1">
                                    <span>{[leg.time, direction, leg.charge_label].filter(Boolean).join(' · ')}</span>
                                    {leg.route_name && (
                                        <span className="text-muted-foreground">
                                            {leg.route_name} · {leg.place}
                                        </span>
                                    )}
                                    {leg.flight_number && <span>Flight {leg.flight_number}</span>}
                                    {leg.bags !== null && <span>{leg.bags} bags</span>}
                                </div>
                            </TableCell>
                            <TableCell>
                                <Link
                                    className="font-medium underline-offset-4 hover:underline"
                                    href={board.base + '/stays/' + leg.stay_id + '/transport'}
                                >
                                    {leg.reference}
                                </Link>
                                <p className="text-muted-foreground">{leg.room}</p>
                            </TableCell>
                            <TableCell>
                                <p>{leg.guest || '—'}</p>
                                {leg.phone && (
                                    <a className="underline-offset-4 hover:underline" href={'tel:' + leg.phone}>
                                        {leg.phone}
                                    </a>
                                )}
                                {board.mode === 'boat' && <p className="text-muted-foreground">{leg.source}</p>}
                            </TableCell>
                            <TableCell>{leg.adults + leg.children}</TableCell>
                            <TableCell className="max-w-48 whitespace-normal break-words">{leg.note || '—'}</TableCell>
                            <TableCell>
                                {board.canManage ? (
                                    <div className="flex flex-wrap items-start gap-2">
                                        <TransportAction
                                            method="put"
                                            url={url + '/tick'}
                                            payload={{ ticked: !leg.ticked }}
                                            label={
                                                leg.ticked
                                                    ? 'Undo tick'
                                                    : leg.direction === 'in'
                                                      ? 'Mark arrived'
                                                      : 'Mark left'
                                            }
                                        />
                                        <EditorDialog label="Note" title={'Trip note · ' + leg.reference}>
                                            {(close) => (
                                                <LegNote url={url + '/note'} note={leg.note ?? ''} close={close} />
                                            )}
                                        </EditorDialog>
                                    </div>
                                ) : leg.ticked ? (
                                    leg.direction === 'in' ? (
                                        'Arrived'
                                    ) : (
                                        'Left'
                                    )
                                ) : null}
                            </TableCell>
                        </TableRow>
                    );
                })}
            </TableBody>
        </Table>
    );
}
