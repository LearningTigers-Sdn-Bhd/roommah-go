import { usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { AuthShared } from '@/types/pms';

export type PaymentSchedule = {
    stages: {
        kind: string;
        label: string;
        amount: string;
        due_at: string;
        status: 'paid' | 'due' | 'overdue' | 'proof';
        status_label: string;
    }[];
    total: string;
    paid: string;
    left_to_pay: string;
};

export function ReservationPaymentSchedule({ schedule }: { schedule?: PaymentSchedule }) {
    const { props } = usePage<{ auth?: AuthShared }>();
    if (!schedule?.stages.length) return null;
    const currency = props.auth?.property?.currency ?? 'MYR';
    return (
        <Card>
            <CardHeader>
                <CardTitle>Payment schedule</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-3 text-sm">
                {schedule.stages.map((stage) => (
                    <div key={stage.kind} className="flex flex-wrap items-center justify-between gap-2 border-b pb-2">
                        <div className="grid gap-1">
                            <span className="font-medium">{stage.label}</span>
                            <span className="tabular-nums text-muted-foreground">
                                Due {stage.due_at.slice(0, 16).replace('T', ' ')}
                            </span>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="tabular-nums">
                                {currency} {stage.amount}
                            </span>
                            <Badge
                                className="capitalize"
                                variant={
                                    stage.status === 'paid'
                                        ? 'success'
                                        : stage.status === 'overdue'
                                          ? 'error'
                                          : 'secondary'
                                }
                            >
                                {stage.status_label}
                            </Badge>
                        </div>
                    </div>
                ))}
                <p className="tabular-nums text-muted-foreground">
                    Paid {currency} {schedule.paid} · Left to pay {currency} {schedule.left_to_pay}
                </p>
            </CardContent>
        </Card>
    );
}
