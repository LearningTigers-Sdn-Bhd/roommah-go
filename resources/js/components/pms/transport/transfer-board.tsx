import { useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { BoardControls } from './board-controls';
import { BoardJobs } from './board-jobs';
import { BoardLegTable } from './board-leg-table';
import { PutOnVan } from './dispatch-editors';
import type { BoardDirection, DispatchProps, Job, LegRow, TransferBoard } from '@/types/transport';

function minutes(value: string | null) {
    const [hour, minute] = (value ?? '00:00').split(':').map(Number);
    return hour * 60 + minute;
}

function coincides(legs: LegRow[], others: LegRow[][], jobs: Job[]) {
    const first = legs[0];
    if (!first?.vehicle_id) {
        return false;
    }
    const start = minutes(first.time);
    const end = start + Math.max(1, ...legs.map((leg) => leg.route_minutes ?? 0));
    return (
        others.some((other) => {
            const row = other[0];
            if (row.run_key === first.run_key || row.vehicle_id !== first.vehicle_id) {
                return false;
            }
            const otherStart = minutes(row.time);
            const otherEnd = otherStart + Math.max(1, ...other.map((leg) => leg.route_minutes ?? 0));
            return start < otherEnd && otherStart < end;
        }) ||
        jobs.some(
            (job) =>
                job.vehicle_id === first.vehicle_id && start <= minutes(job.leaves_at) && minutes(job.leaves_at) < end,
        )
    );
}

function groupRuns(legs: LegRow[]) {
    const groups = new Map<string, LegRow[]>();
    for (const leg of legs) {
        const group = groups.get(leg.run_key);
        if (group) {
            group.push(leg);
        } else {
            groups.set(leg.run_key, [leg]);
        }
    }
    const unassigned = groups.get('') ?? [];
    groups.delete('');
    return { runs: [...groups.values()], unassigned };
}

export function TransfersBoard({ board, ...props }: DispatchProps & { board: TransferBoard }) {
    const [direction, setDirection] = useState<BoardDirection>('both');
    const [selected, setSelected] = useState<number[]>([]);
    const allLegs = board.legs ?? [];
    const visible = allLegs.filter((leg) => direction === 'both' || leg.direction === direction);
    const picked = visible.filter((leg) => selected.includes(leg.id));
    const { runs, unassigned } = groupRuns(visible);
    const allRuns = direction === 'both' ? runs : groupRuns(allLegs).runs;
    const jobs = board.jobs ?? [];
    const toggle = (id: number) =>
        setSelected((ids) => (ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id]));
    return (
        <div className="flex flex-col gap-4">
            <BoardControls
                url={props.base + '/transfers'}
                date={props.date}
                directions={props.directions}
                direction={direction}
                change={(value) => {
                    setDirection(value);
                    setSelected([]);
                }}
                ids={picked.map((leg) => leg.id)}
            />
            <div>
                <PutOnVan board={props} legs={picked} onSuccess={() => setSelected([])} />
            </div>
            {runs.map((legs) => {
                const run = legs[0];
                const pax = legs.reduce((sum, leg) => sum + leg.adults + leg.children, 0);
                const driver = run.driver_name
                    ? run.driver_name + (run.driver_works_for ? ' (' + run.driver_works_for + ')' : '')
                    : 'Driver not set';
                return (
                    <Card key={run.run_key}>
                        <CardHeader>
                            <CardTitle className="tabular-nums">
                                {run.time} · {run.vehicle_name ?? 'Vehicle not set'} · {driver}
                            </CardTitle>
                            <CardDescription className="tabular-nums">
                                {run.vehicle_registration && run.vehicle_registration + ' · '}
                                {pax}
                                {run.vehicle_seats === null ? ' pax' : ' / ' + run.vehicle_seats + ' seats'}
                                {coincides(legs, allRuns, jobs) && (
                                    <span className="text-warning"> · Overlapping van assignment</span>
                                )}
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <BoardLegTable board={props} legs={legs} selected={selected} toggle={toggle} />
                        </CardContent>
                    </Card>
                );
            })}
            <BoardJobs board={props} jobs={jobs} />
            <Card>
                <CardHeader>
                    <CardTitle>No van yet</CardTitle>
                </CardHeader>
                <CardContent>
                    <BoardLegTable board={props} legs={unassigned} selected={selected} toggle={toggle} />
                </CardContent>
            </Card>
        </div>
    );
}
