import { Download, Printer } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { downloadReport } from '@/lib/report-download';
import type { EnumOption } from '@/types/pms';

import { CleaningColumns, type CleaningLayout } from './cleaning-columns';
import { CleaningTaskRow, type CleaningTaskRowData } from './cleaning-task-row';

type Props = {
    board: {
        businessDate: string;
        mineOnly: boolean;
        tasks: CleaningTaskRowData[];
        cleaners: { id: number; name: string }[];
    };
    base: string;
    canUpdate: boolean;
    canAssign: boolean;
    canEditLayout: boolean;
    columns: EnumOption[];
    layout: CleaningLayout;
    statuses: EnumOption[];
};

export function CleaningBoardTable({
    board,
    base,
    canUpdate,
    canAssign,
    canEditLayout,
    columns,
    layout,
    statuses,
}: Props) {
    const [status, setStatus] = useState('');
    const [assignee, setAssignee] = useState('');
    const [selection, setSelection] = useState<number[]>([]);
    const [format, setFormat] = useState<'pdf' | 'csv'>();
    const [error, setError] = useState('');

    const visible = board.tasks.filter(
        (task) => (!status || task.status.value === status) && (!assignee || String(task.assignedTo) === assignee),
    );
    const selected = visible.filter((task) => selection.includes(task.id)).map((task) => task.id);
    const allSelected = visible.length > 0 && selected.length === visible.length;
    const cleanerOptions = [
        { value: '', label: 'All cleaners' },
        ...board.cleaners.map((cleaner) => ({ value: String(cleaner.id), label: cleaner.name })),
    ];

    async function download(next: 'pdf' | 'csv') {
        setFormat(next);
        setError('');
        try {
            await downloadReport(
                `${base}/exports/${next}`,
                { mine: board.mineOnly, status, assignee: Number(assignee), ids: selected },
                `cleaning-${board.businessDate}.${next}`,
            );
        } catch (e) {
            setError(e instanceof Error ? e.message : 'Could not export cleaning tasks.');
        } finally {
            setFormat(undefined);
        }
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>{board.mineOnly ? 'My cleaning tasks' : 'Turnover board'}</CardTitle>
                <CardDescription>Business date {board.businessDate}</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="flex flex-wrap gap-2">
                        <BoardFilter
                            items={[{ value: '', label: 'All statuses' }, ...statuses]}
                            label="Filter by status"
                            value={status}
                            onChange={setStatus}
                        />
                        <BoardFilter
                            items={cleanerOptions}
                            label="Filter by cleaner"
                            value={assignee}
                            onChange={setAssignee}
                        />
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        {selected.length > 0 && (
                            <span className="text-sm text-muted-foreground">{selected.length} selected</span>
                        )}
                        {canEditLayout && <CleaningColumns columns={columns} layout={layout} url={`${base}/layout`} />}
                        <Button
                            size="sm"
                            variant="outline"
                            loading={format === 'pdf'}
                            disabled={!!format || !visible.length}
                            onClick={() => void download('pdf')}
                        >
                            <Printer className="size-4" /> Print PDF
                        </Button>
                        <Button
                            size="sm"
                            variant="outline"
                            loading={format === 'csv'}
                            disabled={!!format || !visible.length}
                            onClick={() => void download('csv')}
                        >
                            <Download className="size-4" /> CSV
                        </Button>
                    </div>
                </div>
                {error && (
                    <p className="text-sm text-destructive" role="alert">
                        {error}
                    </p>
                )}
                {visible.length === 0 ? (
                    <p className="py-8 text-center text-sm text-muted-foreground">No cleaning tasks match this view.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-8">
                                        <input
                                            type="checkbox"
                                            aria-label="Select all visible cleaning tasks"
                                            checked={allSelected}
                                            ref={(el) => {
                                                if (el) el.indeterminate = selected.length > 0 && !allSelected;
                                            }}
                                            onChange={(e) =>
                                                setSelection(e.target.checked ? visible.map((task) => task.id) : [])
                                            }
                                        />
                                    </TableHead>
                                    {layout.columns.map((key) => (
                                        <TableHead key={key}>
                                            {columns.find((col) => col.value === key)?.label}
                                        </TableHead>
                                    ))}
                                    <TableHead className="text-right">Actions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {visible.map((task) => (
                                    <CleaningTaskRow
                                        key={task.id}
                                        task={task}
                                        cleaners={board.cleaners}
                                        canAssign={canAssign}
                                        canUpdate={canUpdate}
                                        columns={layout.columns}
                                        selected={selected.includes(task.id)}
                                        onSelect={(checked) =>
                                            setSelection((ids) =>
                                                checked ? [...ids, task.id] : ids.filter((id) => id !== task.id),
                                            )
                                        }
                                    />
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                )}
            </CardContent>
        </Card>
    );
}

function BoardFilter({
    items,
    value,
    onChange,
    label,
}: {
    items: EnumOption[];
    value: string;
    onChange: (value: string) => void;
    label: string;
}) {
    return (
        <Select items={items} value={value} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger className="w-44" aria-label={label}>
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                {items.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                        {item.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    );
}
