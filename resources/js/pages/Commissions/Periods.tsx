import { Form } from '@inertiajs/react';
import { Percent } from 'lucide-react';
import { useState } from 'react';

import { PropertyShell } from '@/components/pms/admin/property/shell';
import type { Shell } from '@/components/pms/admin/property/types';
import {
    CommissionField,
    FinanceFormErrors,
    FinanceSelect,
    serviceName,
    ServiceOptions,
} from '@/components/pms/commissions/commission-fields';
import { ConfirmDialog } from '@/components/pms/confirm-dialog';
import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type Period = { id: number; service: string; starts_on: string; ends_on: string | null; cancelled_at: string | null };
type Props = { shell: Shell; periods: Period[]; action: string; today: string };

function state(period: Period, today: string) {
    if (period.cancelled_at) return { label: 'Cancelled', dot: 'bg-muted-foreground' };
    if (period.starts_on > today) return { label: 'Scheduled', dot: 'bg-info' };
    if (period.ends_on && period.ends_on < today) return { label: 'Ended', dot: 'bg-muted-foreground' };
    return { label: 'Charging', dot: 'bg-success' };
}

export default function Periods({ shell, periods, action, today }: Props) {
    return (
        <PropertyShell shell={shell} tab="commissions">
            <PageSection
                title="Start a charging period"
                note="Commission is charged for a service only while one of its periods is running."
            >
                <Form
                    action={action}
                    method="post"
                    resetOnSuccess
                    className="grid gap-3 rounded-xl border bg-card p-4 shadow-xs/5 sm:p-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid items-end gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]">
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
                                <Button disabled={processing} type="submit" size="lg" className="sm:h-10">
                                    Start period
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            </PageSection>
            <PageSection title="Charging periods" note="Every period for this property, newest first.">
                {periods.length === 0 ? (
                    <EmptyState
                        icon={Percent}
                        title="No charging periods yet"
                        description="Start a period above to begin charging commission for the booking engine or the channel manager on this property."
                    />
                ) : (
                    <div className="overflow-hidden rounded-xl border bg-card shadow-xs/5">
                        <Table>
                            <TableHeader className="bg-muted/40">
                                <TableRow>
                                    <TableHead>Service</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>From</TableHead>
                                    <TableHead>Through</TableHead>
                                    <TableHead className="text-right">
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {periods.map((period) => {
                                    const current = state(period, today);
                                    return (
                                        <TableRow key={period.id}>
                                            <TableCell className="font-medium">{serviceName(period.service)}</TableCell>
                                            <TableCell>
                                                <span className="inline-flex items-center gap-1.5">
                                                    <span
                                                        aria-hidden
                                                        className={'size-2 rounded-full ' + current.dot}
                                                    />
                                                    {current.label}
                                                </span>
                                            </TableCell>
                                            <TableCell className="tabular-nums">{period.starts_on}</TableCell>
                                            <TableCell className="tabular-nums">
                                                {period.cancelled_at ? '—' : (period.ends_on ?? 'Open')}
                                            </TableCell>
                                            <TableCell>
                                                {!period.cancelled_at && (
                                                    <PeriodActions
                                                        period={period}
                                                        action={`${action}/${period.id}`}
                                                        today={today}
                                                    />
                                                )}
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    </div>
                )}
            </PageSection>
        </PropertyShell>
    );
}

function PeriodActions({ period, action, today }: { period: Period; action: string; today: string }) {
    const [cancelling, setCancelling] = useState(false);
    return (
        <div className="flex flex-wrap items-end justify-end gap-3">
            {!period.ends_on && (
                <Form action={action} method="put" className="grid gap-1">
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
                <>
                    <Button type="button" variant="outline" onClick={() => setCancelling(true)}>
                        Cancel period
                    </Button>
                    <ConfirmDialog
                        open={cancelling}
                        onOpenChange={setCancelling}
                        icon={Percent}
                        tone="danger"
                        title="Cancel this period?"
                        description={`${serviceName(period.service)} will not be charged from ${period.starts_on}.`}
                        action={action}
                        method="delete"
                        confirmLabel="Cancel period"
                        destructive
                        onSuccess={() => setCancelling(false)}
                    />
                </>
            )}
        </div>
    );
}
