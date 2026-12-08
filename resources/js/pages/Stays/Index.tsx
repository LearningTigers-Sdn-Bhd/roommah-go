import { Head, Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { AuthShared, RatePlanSummary, StaySummary, UnitTypeSummary } from '@/types/pms';

type Props = {
    stays: StaySummary[];
    unitTypes: UnitTypeSummary[];
    ratePlans: RatePlanSummary[];
    createUrl: string;
    groupCreateUrl: string;
    packageCreateUrl?: string;
    importUrl?: string;
};

export default function Index({
    stays,
    unitTypes,
    ratePlans,
    createUrl,
    groupCreateUrl,
    packageCreateUrl,
    importUrl,
}: Props) {
    const { props } = usePage<{ auth?: AuthShared }>();
    const currency = props.auth?.property?.currency ?? 'MYR';

    return (
        <AppLayout
            title="Stays"
            actions={
                <>
                    {importUrl && (
                        <Link href={importUrl} className={buttonVariants({ variant: 'outline' })}>
                            Import arrivals
                        </Link>
                    )}
                    <Link href={groupCreateUrl} className={buttonVariants({ variant: 'outline' })}>
                        New group booking
                    </Link>
                    {packageCreateUrl && (
                        <Link href={packageCreateUrl} className={buttonVariants({ variant: 'outline' })}>
                            New package booking
                        </Link>
                    )}
                    <Link href={createUrl} className={buttonVariants()}>
                        <Plus className="size-4" />
                        New booking
                    </Link>
                </>
            }
        >
            <Head title="Stays" />
            <div className="grid gap-4 md:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Inventory</CardTitle>
                        <CardDescription>Active unit types and units for this property.</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {unitTypes.map((ut) => (
                            <div key={ut.id} className="flex items-center justify-between gap-2 text-sm">
                                <span className="font-medium">{ut.name}</span>
                                <span className="text-muted-foreground">
                                    {(ut.units ?? []).map((u) => u.name).join(', ') || 'No units'}
                                </span>
                            </div>
                        ))}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Rate plans</CardTitle>
                        <CardDescription>Active nightly rates ({currency}).</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {ratePlans.map((plan) => (
                            <div key={plan.id} className="flex items-center justify-between gap-2 text-sm">
                                <span className="font-medium">{plan.name}</span>
                                <span className="tabular-nums text-muted-foreground">
                                    {currency} {plan.nightly_rate} / night
                                </span>
                            </div>
                        ))}
                    </CardContent>
                </Card>
            </div>
            <Card>
                <CardHeader>
                    <CardTitle>Bookings</CardTitle>
                    <CardDescription>
                        Open a booking to post nightly charges, record cash payments, and review the folio.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {stays.length === 0 ? (
                        <p className="py-6 text-center text-sm text-muted-foreground">
                            No stays yet. Create your first booking to test the full flow.
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Reference</TableHead>
                                    <TableHead>Guest</TableHead>
                                    <TableHead>Unit</TableHead>
                                    <TableHead>Dates</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Folio</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {stays.map((stay) => (
                                    <TableRow key={stay.id}>
                                        <TableCell className="font-mono text-xs">{stay.reference}</TableCell>
                                        <TableCell className="font-medium">
                                            <div>{stay.guestName}</div>
                                            {stay.packageTag && (
                                                <div className="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                                                    <Badge variant="secondary">Package</Badge>
                                                    <span>{stay.packageTag.packageName}</span>
                                                    {stay.packageTag.summaryLine && (
                                                        <span>· {stay.packageTag.summaryLine}</span>
                                                    )}
                                                </div>
                                            )}
                                        </TableCell>
                                        <TableCell>
                                            {stay.unitName} · {stay.unitTypeName}
                                        </TableCell>
                                        <TableCell className="tabular-nums">
                                            {stay.stayLabel
                                                ? `${stay.arrivalDate} · ${stay.stayLabel}`
                                                : `${stay.arrivalDate} → ${stay.departureDate} (${stay.nights}n)`}
                                        </TableCell>
                                        <TableCell>
                                            <StatusBadge badge={stay.status} />
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <Link
                                                href={stay.folioUrl}
                                                className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                            >
                                                Open folio
                                            </Link>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
