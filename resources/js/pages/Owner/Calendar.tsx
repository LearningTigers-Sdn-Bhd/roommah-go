import { Head, router } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { OwnerLayout } from '@/layouts/owner-layout';

type Props = {
    propertyCode: string;
    calendar: {
        month: string;
        days: string[];
        today: string;
        rows: {
            unitId: number;
            unitName: string;
            unitTypeName: string;
            cells: { date: string; state: 'booked' | 'free' | 'owner_stay' | 'blocked' | 'not_owned' }[];
        }[];
    };
};

const stateClass: Record<string, string> = {
    booked: 'bg-primary text-primary-foreground',
    owner_stay: 'bg-info/20 text-foreground',
    blocked: 'bg-warning/20 text-foreground',
    free: 'bg-muted/30 text-muted-foreground',
    not_owned: 'bg-muted text-muted-foreground/40',
};

const stateShort: Record<string, string> = {
    booked: 'B',
    owner_stay: 'O',
    blocked: 'X',
    free: '·',
    not_owned: '—',
};

export default function OwnerCalendar({ propertyCode, calendar }: Props) {
    return (
        <OwnerLayout
            title="Calendar"
            actions={
                <Input
                    type="month"
                    aria-label="Month"
                    defaultValue={calendar.month}
                    onChange={(e) => {
                        if (e.target.value) {
                            router.get(`/owner/${propertyCode}/calendar`, { month: e.target.value });
                        }
                    }}
                    className="w-44 tabular-nums"
                />
            }
        >
            <Head title={`Calendar · ${calendar.month}`} />

            <Card>
                <CardHeader>
                    <CardTitle className="tabular-nums">{calendar.month}</CardTitle>
                    <CardDescription>Free means no booking is assigned to this unit yet.</CardDescription>
                </CardHeader>
                <CardContent>
                    {calendar.rows.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No owned units in this month.</p>
                    ) : (
                        <div
                            tabIndex={0}
                            role="region"
                            aria-label="Unit availability calendar"
                            className="overflow-x-auto"
                        >
                            <table className="w-full border-collapse text-xs tabular-nums">
                                <thead>
                                    <tr>
                                        <th className="sticky left-0 bg-card px-2 py-2 text-left font-medium">Unit</th>
                                        {calendar.days.map((d) => (
                                            <th key={d} className="px-1 py-2 text-center font-medium">
                                                {d.slice(8)}
                                            </th>
                                        ))}
                                    </tr>
                                </thead>
                                <tbody>
                                    {calendar.rows.map((row) => (
                                        <tr key={row.unitId} className="border-t">
                                            <th className="sticky left-0 bg-card px-2 py-2 text-left font-medium whitespace-nowrap">
                                                {row.unitName}
                                            </th>
                                            {row.cells.map((cell) => (
                                                <td key={cell.date} className="p-0.5 text-center">
                                                    <span
                                                        title={`${cell.date}: ${cell.state}`}
                                                        className={`inline-flex size-6 items-center justify-center rounded ${stateClass[cell.state]}`}
                                                    >
                                                        {stateShort[cell.state]}
                                                    </span>
                                                </td>
                                            ))}
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
