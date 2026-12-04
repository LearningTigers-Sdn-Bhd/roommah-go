import { Form } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { TableCell, TableRow } from '@/components/ui/table';
import type { BadgeData, EnumOption } from '@/types/pms';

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
    const cleanerItems = [
        { value: 'unassigned', label: 'Unassigned' },
        ...cleaners.map((c) => ({ value: String(c.id), label: c.name })),
    ];

    return (
        <TableRow>
            <TableCell>
                <div className="flex flex-col gap-0.5">
                    <div className="flex items-center gap-1.5">
                        <span className="font-medium">{task.unitName}</span>
                        {task.isPriority && <Badge variant="destructive">Priority</Badge>}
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
                {canAssign ? (
                    <Form action={task.assignmentUrl} method="put" className="flex items-center gap-2">
                        {({ processing }) => (
                            <>
                                <Select
                                    name="assigned_to"
                                    items={cleanerItems}
                                    defaultValue={task.assignedTo ? String(task.assignedTo) : 'unassigned'}
                                >
                                    <SelectTrigger className="w-36" aria-label={`Assign cleaner for ${task.unitName}`}>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {cleanerItems.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                                <input type="hidden" name="is_priority" value={task.isPriority ? 'true' : 'false'} />
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Assign
                                </Button>
                            </>
                        )}
                    </Form>
                ) : (
                    <span className="text-sm">{task.assigneeName ?? 'Unassigned'}</span>
                )}
            </TableCell>
            <TableCell>
                {canUpdate ? (
                    <Form action={task.notesUrl} method="put" className="flex items-center gap-2">
                        {({ processing }) => (
                            <>
                                <Input
                                    name="remark"
                                    defaultValue={task.remark ?? ''}
                                    placeholder="Add remark"
                                    aria-label={`Remark for ${task.unitName}`}
                                    className="w-40"
                                />
                                <Button type="submit" size="sm" variant="ghost" loading={processing}>
                                    Save
                                </Button>
                            </>
                        )}
                    </Form>
                ) : (
                    <span className="text-xs text-muted-foreground">{task.remark ?? ''}</span>
                )}
            </TableCell>
            <TableCell className="text-right">
                <div className="flex flex-wrap items-center justify-end gap-1.5">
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
