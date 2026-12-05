import { Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';
import type { BadgeData } from '@/types/pms';

type OwnerUnit = {
    unitId: number;
    unitName: string;
    unitTypeName: string;
    since: string;
    until: string | null;
    sharePercent: string;
    managementFeePercent: string;
    current: boolean;
};

type OwnerStay = {
    stayId: number;
    unitId: number;
    unitName: string;
    unitTypeName: string;
    firstNight: string;
    lastNight: string;
    nights: number;
    guests: string;
    status: BadgeData;
    source: string | null;
    amount: string | null;
};

type Props = {
    dashboard: {
        propertyName: string;
        propertyCode: string;
        ownerName: string;
        currency: string;
        showAmounts: boolean;
        units: OwnerUnit[];
        stats: {
            nightsBookedThisMonth: number;
            occupancyPercentThisMonth: number | null;
            arrivalsNext7Days: number;
            amountThisMonth: string | null;
        };
        upcoming: OwnerStay[];
    };
};

export default function OwnerDashboard({ dashboard }: Props) {
    const base = `/owner/${dashboard.propertyCode}`;

    return (
        <OwnerLayout title={dashboard.ownerName}>
            <Head title={`${dashboard.propertyName} · Owner portal`} />

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Nights booked this month</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{dashboard.stats.nightsBookedThisMonth}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Occupancy this month</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">
                            {dashboard.stats.occupancyPercentThisMonth !== null
                                ? `${dashboard.stats.occupancyPercentThisMonth}%`
                                : '—'}
                        </CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Arrivals next 7 days</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">{dashboard.stats.arrivalsNext7Days}</CardTitle>
                    </CardHeader>
                </Card>
                {dashboard.showAmounts && (
                    <Card>
                        <CardHeader className="pb-2">
                            <CardDescription>Room revenue this month ({dashboard.currency})</CardDescription>
                            <CardTitle className="text-2xl tabular-nums">
                                {dashboard.stats.amountThisMonth ?? '0.00'}
                            </CardTitle>
                        </CardHeader>
                    </Card>
                )}
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Your units</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {dashboard.units.map((u, idx) => (
                        <Link
                            key={`${u.unitId}-${idx}`}
                            href={`${base}/units/${u.unitId}`}
                            className="flex flex-col gap-1 rounded-lg border p-4 transition-colors hover:bg-muted/50"
                        >
                            <div className="flex items-center justify-between gap-2">
                                <span className="font-medium">{u.unitName}</span>
                                <Badge variant={u.current ? 'success' : 'secondary'}>
                                    {u.current ? `${u.sharePercent}%` : 'Ended'}
                                </Badge>
                            </div>
                            <span className="text-sm text-muted-foreground">{u.unitTypeName}</span>
                            <span className="text-xs text-muted-foreground tabular-nums">
                                {u.since} → {u.until ?? 'Present'}
                            </span>
                        </Link>
                    ))}
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-4">
                    <CardTitle>Upcoming stays</CardTitle>
                    <Link href={`${base}/stays`} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        View all stays
                    </Link>
                </CardHeader>
                <CardContent>
                    {dashboard.upcoming.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No upcoming stays assigned to your units.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Upcoming stays" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Unit</TableHead>
                                        <TableHead>Owned nights</TableHead>
                                        <TableHead>Guests</TableHead>
                                        <TableHead>Status</TableHead>
                                        {dashboard.showAmounts && (
                                            <TableHead className="text-right">Amount ({dashboard.currency})</TableHead>
                                        )}
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {dashboard.upcoming.map((s) => (
                                        <TableRow key={`${s.stayId}-${s.unitId}`}>
                                            <TableCell className="font-medium">
                                                <Link href={`${base}/stays/${s.stayId}`} className="underline">
                                                    {s.unitName}
                                                </Link>
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                {s.firstNight} → {s.lastNight} ({s.nights})
                                            </TableCell>
                                            <TableCell>{s.guests}</TableCell>
                                            <TableCell>
                                                <StatusBadge badge={s.status} />
                                            </TableCell>
                                            {dashboard.showAmounts && (
                                                <TableCell className="text-right tabular-nums">
                                                    {s.amount ?? '—'}
                                                </TableCell>
                                            )}
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
