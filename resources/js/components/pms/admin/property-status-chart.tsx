import { Link } from '@inertiajs/react';

import { DashboardCardHeader } from '@/components/pms/admin/dashboard-card-header';
import { Card, CardContent } from '@/components/ui/card';
import type { BadgeData } from '@/types/pms';

export const propertyStatuses: Record<string, BadgeData> = {
    onboarding: { value: 'onboarding', label: 'Onboarding', tone: 'info' },
    pending_approval: { value: 'pending_approval', label: 'Pending approval', tone: 'warning' },
    live: { value: 'live', label: 'Live', tone: 'success' },
    rejected: { value: 'rejected', label: 'Sent back', tone: 'danger' },
    suspended: { value: 'suspended', label: 'Suspended', tone: 'danger' },
};

export const toneDots = {
    success: 'bg-success',
    warning: 'bg-warning',
    info: 'bg-info',
    danger: 'bg-destructive',
    neutral: 'bg-muted-foreground',
};

const toneStrokes = {
    success: 'stroke-success',
    warning: 'stroke-warning',
    info: 'stroke-info',
    danger: 'stroke-destructive',
    neutral: 'stroke-muted-foreground',
};

const radius = 40;
const circumference = 2 * Math.PI * radius;

export function PropertyStatusChart({ counts }: { counts?: { status: string; count: number }[] }) {
    const rows = Object.entries(propertyStatuses).map(([status, badge]) => ({
        status,
        badge,
        count: counts?.find((row) => row.status === status)?.count ?? 0,
    }));
    const total = rows.reduce((sum, row) => sum + row.count, 0);
    let offset = 0;
    return (
        <Card className="min-w-0 rounded-xl">
            <DashboardCardHeader
                title="Property status"
                description="Where every property is in its lifecycle"
                href="/admin/properties"
            />
            <CardContent className="grid gap-5 px-4 pb-4 sm:px-5 sm:pb-5">
                {!counts ? (
                    <p role="status">Loading status…</p>
                ) : (
                    <>
                        <div
                            role="img"
                            aria-label={rows.map((row) => `${row.count} ${row.badge.label}`).join(', ')}
                            className="relative mx-auto size-44"
                        >
                            <svg viewBox="0 0 100 100" aria-hidden className="size-full -rotate-90">
                                <circle
                                    cx="50"
                                    cy="50"
                                    r={radius}
                                    fill="none"
                                    strokeWidth="14"
                                    className="stroke-muted"
                                />
                                {rows
                                    .filter((row) => row.count > 0)
                                    .map((row) => {
                                        const length = (row.count / total) * circumference;
                                        const start = offset;
                                        offset += length;
                                        return (
                                            <circle
                                                key={row.status}
                                                cx="50"
                                                cy="50"
                                                r={radius}
                                                fill="none"
                                                strokeWidth="14"
                                                strokeDasharray={`${Math.max(length - 1, 0.5)} ${circumference}`}
                                                strokeDashoffset={-start}
                                                className={toneStrokes[row.badge.tone ?? 'neutral']}
                                            />
                                        );
                                    })}
                            </svg>
                            <div className="absolute inset-0 grid place-content-center text-center">
                                <strong className="text-3xl leading-none font-semibold tabular-nums">{total}</strong>
                                <span className="text-xs text-muted-foreground">properties</span>
                            </div>
                        </div>
                        <ul className="grid gap-1 text-sm">
                            {rows.map(({ status, badge, count }) => (
                                <li key={status}>
                                    <Link
                                        href={'/admin/properties?status=' + status}
                                        className="flex items-center gap-2.5 rounded-md px-2 py-1 hover:bg-muted"
                                    >
                                        <span
                                            aria-hidden
                                            className={'size-2 rounded-full ' + toneDots[badge.tone ?? 'neutral']}
                                        />
                                        <span className="flex-1">{badge.label}</span>
                                        <span className="font-medium tabular-nums">{count}</span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </>
                )}
            </CardContent>
        </Card>
    );
}
