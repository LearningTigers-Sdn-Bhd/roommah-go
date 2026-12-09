import { useForm } from '@inertiajs/react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { CrewFields, crewSelection } from './crew-fields';
import { EditorDialog } from './editor-dialog';
import { FormErrors, numeric, SaveTransport, selectOptions, TransportInput, TransportSelect } from './fields';
import { TransportAction } from './transport-action';
import type { DispatchProps, Job } from '@/types/transport';

function JobEditor({ board, job, close }: { board: DispatchProps; job?: Job; close: () => void }) {
    const form = useForm({
        mode: board.mode,
        date: board.date,
        job_type: job?.job_type ?? board.jobTypes?.[0]?.value ?? '',
        leaves_at: job?.leaves_at ?? '',
        vehicle_id: job?.vehicle_id ?? null,
        crew: crewSelection(job?.crew),
        note: job?.note ?? '',
    });
    const { data, setData } = form;
    const url = board.base + '/transport/jobs' + (job ? '/' + job.id : '');
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.submit(job ? 'put' : 'post', url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                <TransportSelect
                    label="Job type"
                    name="job_type"
                    items={board.jobTypes ?? []}
                    value={data.job_type}
                    change={(value) => setData('job_type', value ?? '')}
                />
                <TransportInput
                    label="Leaves"
                    name="leaves_at"
                    type="time"
                    required
                    value={data.leaves_at}
                    onChange={(event) => setData('leaves_at', event.target.value)}
                />
                <TransportSelect
                    label={board.mode === 'boat' ? 'Boat' : 'Van'}
                    name="vehicle_id"
                    items={selectOptions(board.vehicles ?? [], data.vehicle_id)}
                    value={data.vehicle_id}
                    empty="No vehicle"
                    change={(value) => setData('vehicle_id', numeric(value))}
                />
                <TransportInput
                    label="Note"
                    name="note"
                    value={data.note}
                    maxLength={500}
                    required={data.job_type === 'other'}
                    onChange={(event) => setData('note', event.target.value)}
                />
            </div>
            <CrewFields
                crew={board.crew ?? []}
                value={data.crew}
                change={(value) => setData('crew', value)}
                road={board.mode === 'road'}
            />
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}

export function BoardJobs({ board, jobs }: { board: DispatchProps; jobs: Job[] }) {
    const title = board.mode === 'boat' ? 'Boat jobs' : 'Van jobs';
    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                <CardTitle>{title}</CardTitle>
                {board.canDispatch && (
                    <EditorDialog label="Add job" sheet={board.mode === 'boat'}>
                        {(close) => <JobEditor board={board} close={close} />}
                    </EditorDialog>
                )}
            </CardHeader>
            <CardContent>
                {jobs.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No jobs on this date.</p>
                ) : (
                    <ul className="divide-y">
                        {jobs.map((job) => {
                            const url = board.base + '/transport/jobs/' + job.id;
                            const label =
                                board.jobTypes?.find((item) => item.value === job.job_type)?.label ?? job.job_type;
                            return (
                                <li
                                    key={job.id}
                                    className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm"
                                >
                                    <div className="min-w-0 tabular-nums">
                                        <p className="font-medium">
                                            {job.leaves_at} · {label}
                                            {job.done_at ? ' · Done' : ''}
                                        </p>
                                        <p className="break-words text-muted-foreground">
                                            {[
                                                job.vehicle_name,
                                                job.crew.map((member) => member.name).join(', '),
                                                job.note,
                                            ]
                                                .filter(Boolean)
                                                .join(' · ')}
                                        </p>
                                    </div>
                                    {board.canManage && (
                                        <div className="flex flex-wrap gap-2">
                                            <TransportAction
                                                method="put"
                                                url={url + '/done'}
                                                label={job.done_at ? 'Undo done' : 'Mark done'}
                                                payload={{ done: !job.done_at }}
                                            />
                                            {board.canDispatch && !job.done_at && (
                                                <>
                                                    <EditorDialog label="Edit job" sheet={board.mode === 'boat'}>
                                                        {(close) => <JobEditor board={board} job={job} close={close} />}
                                                    </EditorDialog>
                                                    <TransportAction
                                                        method="delete"
                                                        url={url}
                                                        label="Delete job"
                                                        confirm="Delete this job?"
                                                    />
                                                </>
                                            )}
                                        </div>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
}
