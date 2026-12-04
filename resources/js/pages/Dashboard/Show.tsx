import { Head, Link } from '@inertiajs/react';
import { AlertTriangle, CalendarDays, Plus } from 'lucide-react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type DashboardProps = {
    dashboard: {
        businessDate: string;
        currency: string;
        alert: { tone: string; message: string; url: string } | null;
        arrivals: { remaining: number; total: number; url: string };
        departures: { remaining: number; total: number; url: string };
        cleaning: { dirty: number; toInspect: number; blocked: number; url: string } | null;
        month: { label: string; postedRevenue: string; bookedNights: number; bookedAmount: string };
        tonight: {
            occupied: number;
            blocked: number;
            available: number;
            total: number;
            occupancyPct: number;
            forecast: {
                date: string;
                label: string;
                occupied: number;
                available: number;
                total: number;
                occupancyPct: number;
            }[];
        };
        todo: {
            kind: string;
            badge: BadgeData;
            stayId: number;
            reference: string;
            guestName: string;
            unitName: string;
            detail: string;
            actionUrl: string;
            actionLabel: string;
        }[];
        todoTotal: number;
    };
    canManage: boolean;
    canRunAudit: boolean;
    createUrl: string;
    calendarUrl: string;
    staysUrl: string;
    nightAuditUrl: string;
};

export default function DashboardShow({
    dashboard,
    canManage,
    canRunAudit,
    createUrl,
    calendarUrl,
    staysUrl,
    nightAuditUrl,
}: DashboardProps) {
    return (
        <AppLayout
            title="Dashboard"
            actions={
                <>
                    {canManage && (
                        <Link href={createUrl} className={buttonVariants({ size: 'sm' })}>
                            <Plus className="size-4" aria-hidden="true" />
                            New booking
                        </Link>
                    )}
                    <Link href={calendarUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        <CalendarDays className="size-4" aria-hidden="true" />
                        Calendar
                    </Link>
                    {canRunAudit && (
                        <Link href={nightAuditUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            Night audit
                        </Link>
                    )}
                </>
            }
        >
            <Head title="Dashboard" />

            {dashboard.alert && (
                <div
                    role="alert"
                    className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm"
                >
                    <div className="flex items-center gap-2">
                        <AlertTriangle className="size-4 shrink-0 text-warning" aria-hidden="true" />
                        <span>{dashboard.alert.message}</span>
                    </div>
                    <Link href={dashboard.alert.url} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Open audit
                    </Link>
                </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Link href={dashboard.arrivals.url} className="block">
                    <Card className="h-full transition-colors hover:border-primary/40">
                        <CardHeader className="pb-2">
                            <CardDescription>Arrivals</CardDescription>
                            <CardTitle className="text-2xl tabular-nums">
                                {dashboard.arrivals.remaining} of {dashboard.arrivals.total}
                            </CardTitle>
                        </CardHeader>
                        <CardContent className="text-xs text-muted-foreground">To check in today</CardContent>
                    </Card>
                </Link>

                <Link href={dashboard.departures.url} className="block">
                    <Card className="h-full transition-colors hover:border-primary/40">
                        <CardHeader className="pb-2">
                            <CardDescription>Departures</CardDescription>
                            <CardTitle className="text-2xl tabular-nums">
                                {dashboard.departures.remaining} of {dashboard.departures.total}
                            </CardTitle>
                        </CardHeader>
                        <CardContent className="text-xs text-muted-foreground">To check out today</CardContent>
                    </Card>
                </Link>

                {dashboard.cleaning && (
                    <Link href={dashboard.cleaning.url} className="block">
                        <Card className="h-full transition-colors hover:border-primary/40">
                            <CardHeader className="pb-2">
                                <CardDescription>Cleaning</CardDescription>
                                <CardTitle className="text-2xl tabular-nums">
                                    {dashboard.cleaning.dirty} dirty
                                </CardTitle>
                            </CardHeader>
                            <CardContent className="text-xs text-muted-foreground tabular-nums">
                                {dashboard.cleaning.toInspect} to inspect · {dashboard.cleaning.blocked} blocked
                            </CardContent>
                        </Card>
                    </Link>
                )}

                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>{dashboard.month.label}</CardDescription>
                        <CardTitle className="text-2xl tabular-nums">
                            {dashboard.currency} {dashboard.month.postedRevenue}
                        </CardTitle>
                    </CardHeader>
                    <CardContent className="text-xs text-muted-foreground tabular-nums">
                        Posted to date · {dashboard.month.bookedNights} nights booked ({dashboard.currency}{' '}
                        {dashboard.month.bookedAmount})
                    </CardContent>
                </Card>
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                <Card className="lg:col-span-2">
                    <CardHeader className="flex flex-row items-center justify-between gap-2">
                        <div>
                            <CardTitle>To do today</CardTitle>
                            <CardDescription>Business date {dashboard.businessDate}</CardDescription>
                        </div>
                        <Badge variant="outline" className="tabular-nums">
                            {dashboard.todoTotal} items
                        </Badge>
                    </CardHeader>
                    <CardContent>
                        {dashboard.todo.length === 0 ? (
                            <div className="flex flex-col items-center gap-2 py-8 text-center text-sm text-muted-foreground">
                                <p>Nothing left for today. All arrivals are in and all departures are out.</p>
                                <Link href={staysUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                    Browse all stays
                                </Link>
                            </div>
                        ) : (
                            <div className="divide-y">
                                {dashboard.todo.map((item) => (
                                    <div
                                        key={`${item.kind}-${item.stayId}`}
                                        className="flex flex-wrap items-center justify-between gap-3 py-3"
                                    >
                                        <div className="flex min-w-0 flex-col gap-1">
                                            <div className="flex items-center gap-2">
                                                <StatusBadge badge={item.badge} />
                                                <span className="truncate font-medium">{item.guestName}</span>
                                            </div>
                                            <p className="text-xs text-muted-foreground tabular-nums">
                                                {item.unitName ? `${item.unitName} · ` : ''}
                                                {item.reference} · {item.detail}
                                            </p>
                                        </div>
                                        <Link
                                            href={item.actionUrl}
                                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                        >
                                            {item.actionLabel}
                                        </Link>
                                    </div>
                                ))}
                            </div>
                        )}
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Tonight</CardTitle>
                        <CardDescription className="tabular-nums">
                            {dashboard.tonight.occupancyPct}% occupied · {dashboard.tonight.available} units free
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3">
                        <div className="text-sm text-muted-foreground tabular-nums">
                            {dashboard.tonight.occupied} booked · {dashboard.tonight.blocked} blocked ·{' '}
                            {dashboard.tonight.total} total active units
                        </div>
                        <div className="flex flex-col gap-2">
                            {dashboard.tonight.forecast.map((pt) => (
                                <div key={pt.date} className="flex items-center gap-3 text-xs tabular-nums">
                                    <span className="w-14 shrink-0 text-muted-foreground">{pt.label}</span>
                                    <div className="h-2 flex-1 overflow-hidden rounded-full bg-muted">
                                        <div
                                            className="h-full rounded-full bg-primary"
                                            style={{ width: `${pt.occupancyPct}%` }}
                                        />
                                    </div>
                                    <span className="w-20 text-right">
                                        {pt.occupancyPct}% ({pt.available} free)
                                    </span>
                                </div>
                            ))}
                        </div>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
