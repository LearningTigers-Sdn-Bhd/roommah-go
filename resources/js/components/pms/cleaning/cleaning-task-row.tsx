import { Form } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { TableCell, TableRow } from '@/components/ui/table';
import type { BadgeData, EnumOption } from '@/types/pms';

import { CleaningAssignment, CleaningNotes } from './task-details-dialogs';

export type CleaningTaskRowData = {
    id: number;
    unitId: number;
    unitName: string;
    unitTypeName: string;
    scheduledDate: string;
    triggerLabel: string;
    stayReference: string | null;
    nextArrival: string | null;
    status: BadgeData;
    allowedMoves: EnumOption[];
    isPriority: boolean;
    doNotDisturb: boolean;
    needsMaintenance: boolean;
    isBlocked: boolean;
    assignedTo: number | null;
    assigneeName: string | null;
    startedAt: string | null;
    finishedAt: string | null;
    remark: string | null;
    startUrl: string;
    statusUrl: string;
    assignmentUrl: string;
    notesUrl: string;
};

type Props = {
    task: CleaningTaskRowData;
    cleaners: { id: number; name: string }[];
    canUpdate: boolean;
    canAssign: boolean;
};

export function CleaningTaskRow({ task, cleaners, canUpdate, canAssign }: Props) {
    return (
        <TableRow>
            <TableCell>
                <div className="flex flex-col gap-0.5">
                    <div className="flex items-center gap-1.5">
                        <span className="font-medium">{task.unitName}</span>
                        {task.isPriority && <Badge variant="destructive">Priority</Badge>}
                        {task.doNotDisturb && <Badge variant="outline">Do not disturb</Badge>}
                        {task.needsMaintenance && <Badge variant="outline">Maintenance</Badge>}
                    </div>
                    <span className="text-xs text-muted-foreground">
                        {task.unitTypeName} · {task.triggerLabel}
                        {task.stayReference ? ` (${task.stayReference})` : ''}
                    </span>
                </div>
            </TableCell>
            <TableCell>
                {task.isBlocked ? <Badge variant="destructive">Blocked</Badge> : <StatusBadge badge={task.status} />}
            </TableCell>
            <TableCell className="text-xs text-muted-foreground tabular-nums">
                <div>Due {task.scheduledDate}</div>
                {task.nextArrival && <div>Next arrival: {task.nextArrival}</div>}
                {task.startedAt && (
                    <div>
                        {task.startedAt}
                        {task.finishedAt ? ` to ${task.finishedAt}` : ' (in progress)'}
                    </div>
                )}
            </TableCell>
            <TableCell>
                <span className="text-sm">{task.assigneeName ?? 'Unassigned'}</span>
            </TableCell>
            <TableCell>
                <span className="text-xs text-muted-foreground">{task.remark}</span>
            </TableCell>
            <TableCell className="text-right">
                <div className="flex flex-wrap items-center justify-end gap-1.5">
                    {canAssign && <CleaningAssignment task={task} cleaners={cleaners} />}
                    {canUpdate && <CleaningNotes task={task} />}
                    {canUpdate && !task.isBlocked && task.status.value === 'pending' && (
                        <Form action={task.startUrl} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Start
                                </Button>
                            )}
                        </Form>
                    )}
                    {task.allowedMoves.map((move) => (
                        <Form key={move.value} action={task.statusUrl} method="put">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="status" value={move.value} />
                                    <Button
                                        type="submit"
                                        size="sm"
                                        variant={
                                            move.value === 'clean' || move.value === 'inspected' ? 'default' : 'outline'
                                        }
                                        loading={processing}
                                    >
                                        Mark {move.label.toLowerCase()}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ))}
                </div>
            </TableCell>
        </TableRow>
    );
}
