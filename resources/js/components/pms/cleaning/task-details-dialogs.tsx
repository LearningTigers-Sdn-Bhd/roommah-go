import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

import type { CleaningTaskRowData } from './cleaning-task-row';

export function CleaningAssignment({
    task,
    cleaners,
}: {
    task: CleaningTaskRowData;
    cleaners: { id: number; name: string }[];
}) {
    const [open, setOpen] = useState(false);
    const cleanerItems = [
        { value: 'unassigned', label: 'Unassigned' },
        ...cleaners.map((cleaner) => ({ value: String(cleaner.id), label: cleaner.name })),
    ];

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="ghost" />}>Assign</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Assign cleaning for {task.unitName}</DialogTitle>
                </DialogHeader>
                <Form
                    action={task.assignmentUrl}
                    method="put"
                    onSuccess={() => setOpen(false)}
                    className="flex flex-col gap-4"
                >
                    {({ processing }) => (
                        <>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor={`cleaner-${task.id}`}>Cleaner</Label>
                                <Select
                                    name="assigned_to"
                                    items={cleanerItems}
                                    defaultValue={String(task.assignedTo ?? 'unassigned')}
                                >
                                    <SelectTrigger id={`cleaner-${task.id}`}>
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
                            </div>
                            <Label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="is_priority"
                                    value="true"
                                    defaultChecked={task.isPriority}
                                />
                                Priority
                            </Label>
                            {task.needsMaintenance && (
                                <Label className="flex items-center gap-2">
                                    <input type="checkbox" name="clear_maintenance" value="true" />
                                    Clear maintenance flag
                                </Label>
                            )}
                            <DialogFooter>
                                <Button type="submit" loading={processing}>
                                    Save assignment
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

export function CleaningNotes({ task }: { task: CleaningTaskRowData }) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="ghost" />}>Notes</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Cleaning notes for {task.unitName}</DialogTitle>
                </DialogHeader>
                <Form
                    action={task.notesUrl}
                    method="put"
                    onSuccess={() => setOpen(false)}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor={`remark-${task.id}`}>Remark</Label>
                                <Input
                                    id={`remark-${task.id}`}
                                    name="remark"
                                    maxLength={500}
                                    defaultValue={task.remark ?? ''}
                                />
                                {errors.remark && <p className="text-sm text-destructive">{errors.remark}</p>}
                            </div>
                            {task.needsMaintenance ? (
                                <p className="text-sm text-muted-foreground">Maintenance is flagged.</p>
                            ) : (
                                <Label className="flex items-center gap-2">
                                    <input type="checkbox" name="needs_maintenance" value="true" />
                                    Flag for maintenance
                                </Label>
                            )}
                            <DialogFooter>
                                <Button type="submit" loading={processing}>
                                    Save notes
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
