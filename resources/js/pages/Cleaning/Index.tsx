import { Form, Head, Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useMemo, useState } from 'react';

import type { CleaningTaskRowData } from '@/components/pms/cleaning/cleaning-task-row';
import { CleaningBoardTable } from '@/components/pms/cleaning/cleaning-board-table';
import type { CleaningLayout } from '@/components/pms/cleaning/cleaning-columns';
import { DoNotDisturb, type CleaningUnitOption } from '@/components/pms/cleaning/do-not-disturb';
import type { CleaningDormUnitData } from '@/components/pms/cleaning/dorm-beds-card';
import { DormBedsCard } from '@/components/pms/cleaning/dorm-beds-card';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    board: {
        businessDate: string;
        mineOnly: boolean;
        summary: {
            pending: number;
            inProgress: number;
            clean: number;
            inspected: number;
            blocked: number;
            myCount: number;
        };
        tasks: CleaningTaskRowData[];
        dormUnits?: CleaningDormUnitData[];
        cleaners: { id: number; name: string }[];
        units: CleaningUnitOption[];
    };
    canUpdate: boolean;
    canAssign: boolean;
    layout: CleaningLayout;
    columns: EnumOption[];
    statuses: EnumOption[];
    canEditLayout: boolean;
    baseUrl: string;
};

export default function CleaningIndex({
    board,
    canUpdate,
    canAssign,
    baseUrl,
    layout,
    columns,
    statuses,
    canEditLayout,
}: Props) {
    const [createOpen, setCreateOpen] = useState(false);

    const unitItems = useMemo(() => board.units.map((u) => ({ value: String(u.id), label: u.name })), [board.units]);

    return (
        <AppLayout
            title="Cleaning turnovers"
            actions={
                canAssign && unitItems.length > 0 ? (
                    <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                        <DialogTrigger render={<Button size="sm" />}>
                            <Plus className="size-4" aria-hidden="true" />
                            New turnover task
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Create manual turnover task</DialogTitle>
                            </DialogHeader>
                            <Form
                                action={`${baseUrl}/cleaning/tasks`}
                                method="post"
                                onSuccess={() => setCreateOpen(false)}
                                className="flex flex-col gap-4"
                            >
                                {({ processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="manual_unit_id">Unit</Label>
                                            <Select name="unit_id" items={unitItems} defaultValue={unitItems[0]?.value}>
                                                <SelectTrigger id="manual_unit_id">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {unitItems.map((u) => (
                                                        <SelectItem key={u.value} value={u.value}>
                                                            {u.label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="manual_remark">Remark (optional)</Label>
                                            <Input id="manual_remark" name="remark" placeholder="Deep clean bathroom" />
                                        </div>
                                        <DialogFooter>
                                            <Button
                                                type="button"
                                                variant="outline"
                                                onClick={() => setCreateOpen(false)}
                                            >
                                                Cancel
                                            </Button>
                                            <Button type="submit" loading={processing}>
                                                Create task
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        </DialogContent>
                    </Dialog>
                ) : undefined
            }
        >
            <Head title="Cleaning turnovers" />

            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                <Card>
                    <CardHeader className="pb-1">
                        <CardDescription>Dirty</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{board.summary.pending}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-1">
                        <CardDescription>In progress</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{board.summary.inProgress}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-1">
                        <CardDescription>Clean (to inspect)</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{board.summary.clean}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-1">
                        <CardDescription>Inspected</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{board.summary.inspected}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-1">
                        <CardDescription>Blocked</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{board.summary.blocked}</CardTitle>
                    </CardHeader>
                </Card>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                    <Link
                        href={`${baseUrl}/cleaning`}
                        className={buttonVariants({ size: 'sm', variant: !board.mineOnly ? 'default' : 'outline' })}
                    >
                        All turnovers
                    </Link>
                    <Link
                        href={`${baseUrl}/cleaning?mine=1`}
                        className={buttonVariants({ size: 'sm', variant: board.mineOnly ? 'default' : 'outline' })}
                    >
                        <span>My tasks</span>
                        <Badge variant={board.mineOnly ? 'secondary' : 'outline'} className="tabular-nums">
                            {board.summary.myCount}
                        </Badge>
                    </Link>
                </div>
            </div>

            <DoNotDisturb
                units={board.units}
                baseUrl={baseUrl}
                businessDate={board.businessDate}
                canUpdate={canUpdate}
            />

            <CleaningBoardTable
                key={`${baseUrl}-${board.businessDate}-${board.mineOnly}`}
                board={board}
                base={`${baseUrl}/cleaning`}
                canUpdate={canUpdate}
                canAssign={canAssign}
                canEditLayout={canEditLayout}
                columns={columns}
                layout={layout}
                statuses={statuses}
            />

            <DormBedsCard dormUnits={board.dormUnits ?? []} />
        </AppLayout>
    );
}
