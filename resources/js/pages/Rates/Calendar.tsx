import { Head } from '@inertiajs/react';

import { RateCalendarCellEditor, type RateCell } from '@/components/pms/rates/rate-calendar-cell';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface CalendarData {
    from: string;
    to: string;
    dates: string[];
    groups: {
        unit_type_id: number;
        unit_type_name: string;
        availability: { date: string; available: number; booked: number }[];
        plans: {
            derived: boolean;
            plan_id: number;
            plan_name: string;
            cells: RateCell[];
        }[];
    }[];
}

export default function RateCalendar({
    calendar,
    canManage,
    updateUrl,
}: {
    calendar: CalendarData;
    canManage: boolean;
    updateUrl: string;
}) {
    return (
        <AppLayout title="Rate calendar">
            <Head title="Rate calendar" />
            <Card>
                <CardHeader>
                    <CardTitle>
                        Rate calendar ({calendar.from} – {calendar.to})
                    </CardTitle>
                </CardHeader>
                <CardContent className="overflow-x-auto">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Unit type / Plan</TableHead>
                                {calendar.dates.map((d) => (
                                    <TableHead key={d} className="tabular-nums">
                                        {d}
                                    </TableHead>
                                ))}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {calendar.groups.map((group) =>
                                group.plans.map((plan) => (
                                    <TableRow key={`${group.unit_type_id}-${plan.plan_id}`}>
                                        <TableCell className="font-medium">
                                            {group.unit_type_name} · {plan.plan_name}
                                            {plan.derived && ' · Derived'}
                                        </TableCell>
                                        {plan.cells.map((cell) => (
                                            <TableCell key={cell.date} className="tabular-nums">
                                                {canManage ? (
                                                    <RateCalendarCellEditor
                                                        cell={cell}
                                                        plan={plan.plan_name}
                                                        planId={plan.plan_id}
                                                        unitTypeId={group.unit_type_id}
                                                        derived={plan.derived}
                                                        action={updateUrl}
                                                    />
                                                ) : cell.stop_sell ? (
                                                    'Stop'
                                                ) : (
                                                    (cell.amount ?? '—')
                                                )}
                                            </TableCell>
                                        ))}
                                    </TableRow>
                                )),
                            )}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
