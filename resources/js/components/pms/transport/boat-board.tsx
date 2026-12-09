import { Link } from '@inertiajs/react';
import { useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { BoardControls } from './board-controls';
import { BoardJobs } from './board-jobs';
import { BoardLegTable } from './board-leg-table';
import { MoveBoatGuests } from './dispatch-editors';
import { AddExtraTrip, SailingActions } from './sailing-actions';
import { sailingLabel } from './stay-leg';
import type { BoatBoard, BoardDirection, DispatchProps, GuestRow } from '@/types/transport';

export function BoatsBoard({ board, ...props }: DispatchProps & { board: BoatBoard }) {
    const [direction, setDirection] = useState<BoardDirection>('both');
    const [selected, setSelected] = useState<number[]>([]);
    const show = (value: string) => direction === 'both' || direction === value;
    const legs = (board.legs ?? []).filter((row) => show(row.direction));
    const sailings = (board.sailings ?? []).filter((row) => show(row.direction));
    const notSet = (board.not_set ?? []).filter((row) => show(row.direction));
    const picked = legs.filter((leg) => selected.includes(leg.id));
    const toggle = (id: number) =>
        setSelected((ids) => (ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id]));
    return (
        <div className="flex flex-col gap-4">
            <BoardControls
                url={props.base + '/boats'}
                date={props.date}
                directions={props.directions}
                direction={direction}
                change={(value) => {
                    setDirection(value);
                    setSelected([]);
                }}
                ids={picked.map((leg) => leg.id)}
            />
            <div className="flex flex-wrap gap-2">
                {props.canDispatch && <AddExtraTrip board={props} />}
                <MoveBoatGuests board={props} legs={picked} sailings={sailings} onSuccess={() => setSelected([])} />
            </div>
            {sailings.map((sailing) => {
                const dir = props.directions.find((item) => item.value === sailing.direction)?.label;
                const crew = sailing.crew
                    .map((member) => member.name + (member.in_charge ? ' (in charge)' : ''))
                    .join(', ');
                return (
                    <Card key={sailing.key}>
                        <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-2">
                            <div>
                                <CardTitle className="tabular-nums">
                                    {dir} · {sailingLabel(sailing)}
                                </CardTitle>
                                <CardDescription className="tabular-nums">
                                    {sailing.cancelled
                                        ? 'Cancelled'
                                        : sailing.pax +
                                          (sailing.limit === null ? ' pax' : ' / ' + sailing.limit + ' seats')}
                                    {sailing.changed ? ' · Time changed' : ''}
                                    {crew ? ' · ' + crew : ''}
                                    {sailing.limit !== null && sailing.pax > sailing.limit && (
                                        <span className="text-warning"> · Over capacity</span>
                                    )}
                                </CardDescription>
                            </div>
                            <SailingActions board={props} sailing={sailing} />
                        </CardHeader>
                        <CardContent>
                            <BoardLegTable
                                board={props}
                                legs={legs.filter((leg) => leg.run_key === sailing.key)}
                                selected={selected}
                                toggle={toggle}
                            />
                        </CardContent>
                    </Card>
                );
            })}
            {[
                { key: 'private', label: 'Charter' },
                { key: 'own', label: 'Own boat' },
            ].map((group) => (
                <Card key={group.key}>
                    <CardHeader>
                        <CardTitle>{group.label}</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <BoardLegTable
                            board={props}
                            legs={legs.filter((leg) => leg.run_key === group.key)}
                            selected={selected}
                            toggle={toggle}
                        />
                    </CardContent>
                </Card>
            ))}
            <BoardJobs board={props} jobs={board.jobs ?? []} />
            <MissingBoats rows={notSet} props={props} />
        </div>
    );
}

function MissingBoats({ rows, props }: { rows: GuestRow[]; props: DispatchProps }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Boat not set</CardTitle>
            </CardHeader>
            <CardContent>
                {rows.length === 0 ? (
                    <p className="text-sm text-muted-foreground">All guests have a boat trip.</p>
                ) : (
                    <ul className="divide-y">
                        {rows.map((row) => (
                            <li
                                key={String(row.stay_id) + row.direction}
                                className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm"
                            >
                                <div>
                                    <p className="font-medium">
                                        {row.guest} · {row.room}
                                    </p>
                                    <p className="text-muted-foreground">
                                        {props.directions.find((item) => item.value === row.direction)?.label} ·{' '}
                                        {row.adults + row.children} pax
                                        {row.phone ? ' · ' + row.phone : ''}
                                    </p>
                                </div>
                                <Link
                                    className="font-medium underline-offset-4 hover:underline"
                                    href={props.base + '/stays/' + row.stay_id + '/transport'}
                                >
                                    {row.reference}
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
}
