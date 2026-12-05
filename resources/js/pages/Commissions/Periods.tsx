import { Form, Link } from '@inertiajs/react';

import {
    CommissionField,
    FinanceFormErrors,
    FinanceSelect,
    serviceName,
    ServiceOptions,
} from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Period = { id: number; service: string; starts_on: string; ends_on: string | null; cancelled_at: string | null };
type Props = { property: string; periods: Period[]; action: string; today: string };

export default function Periods({ property, periods, action, today }: Props) {
    return (
        <AppLayout title={`Commission periods · ${property}`}>
            <Link className="text-sm underline" href="/admin/properties">
                Properties
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>Start a charging period</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form action={action} method="post" resetOnSuccess className="grid gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-wrap items-end gap-3">
                                    <FinanceSelect label="Service" name="service">
                                        <ServiceOptions />
                                    </FinanceSelect>
                                    <CommissionField
                                        label="First charge date"
                                        name="starts_on"
                                        type="date"
                                        min={today}
                                        required
                                    />
                                    <Button disabled={processing} type="submit">
                                        Start period
                                    </Button>
                                </div>
                                <FinanceFormErrors errors={errors} />
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Service</TableHead>
                        <TableHead>From</TableHead>
                        <TableHead>Through</TableHead>
                        <TableHead>Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {periods.map((period) => (
                        <TableRow key={period.id}>
                            <TableCell>{serviceName(period.service)}</TableCell>
                            <TableCell>{period.starts_on}</TableCell>
                            <TableCell>{period.cancelled_at ? 'Cancelled' : (period.ends_on ?? 'Open')}</TableCell>
                            <TableCell>
                                {!period.cancelled_at && (
                                    <PeriodActions period={period} action={`${action}/${period.id}`} today={today} />
                                )}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}

function PeriodActions({ period, action, today }: { period: Period; action: string; today: string }) {
    return (
        <div className="flex flex-wrap items-end gap-3">
            {!period.ends_on && (
                <Form action={action} method="put" className="grid gap-2">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex items-end gap-2">
                                <CommissionField
                                    label="Last charge date"
                                    name="ends_on"
                                    type="date"
                                    min={period.starts_on > today ? period.starts_on : today}
                                    required
                                />
                                <Button type="submit" disabled={processing} variant="outline">
                                    Stop
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
            {period.starts_on > today && (
                <Form action={action} method="delete">
                    {({ errors, processing }) => (
                        <>
                            <Button type="submit" disabled={processing} variant="outline">
                                Cancel period
                            </Button>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
        </div>
    );
}
