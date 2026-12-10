import { Head, Link } from '@inertiajs/react';

import { ArrowRight, Building2, CheckCheck, ChevronRight, ClipboardList, Hourglass } from 'lucide-react';
import { FinanceSummary, type DashboardFinanceData } from '@/components/pms/admin/dashboard-finance';
import { DashboardCardHeader } from '@/components/pms/admin/dashboard-card-header';
import { PropertyGrowth } from '@/components/pms/admin/property-growth';
import { PropertyStatusChart, propertyStatuses, toneDots } from '@/components/pms/admin/property-status-chart';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Summary = DashboardFinanceData & {
    statuses: { status: string; count: number }[];
    recent: { code: string; name: string; status: string; changed_at: string }[];
    growth: { month: string; signups: number; live: number }[];
};

type Props = {
    todo?: { label: string; href: string; count: number }[];
    summary?: Summary;
};

function PropertyStatus({ status }: { status: string }) {
    const badge = propertyStatuses[status];
    return (
        <span className="inline-flex items-center gap-1.5">
            <span aria-hidden className={'size-2 rounded-full ' + toneDots[badge?.tone ?? 'neutral']} />
            {badge?.label ?? status}
        </span>
    );
}

export default function Dashboard({ todo, summary }: Props) {
    const latest = summary?.growth.at(-1);
    const total = summary?.statuses.reduce((sum, row) => sum + row.count, 0);
    const count = (status: string) =>
        summary?.statuses.find((row) => row.status === status)?.count ?? (summary ? 0 : undefined);
    const metrics = [
        {
            label: 'Total properties',
            note: 'Across the platform',
            href: '/admin/properties',
            value: total,
            icon: Building2,
        },
        {
            label: 'Live properties',
            note: 'Approved and operating',
            href: '/admin/properties?status=live',
            value: count('live'),
            icon: CheckCheck,
        },
        {
            label: 'Awaiting approval',
            note: 'Sent for review',
            href: '/admin/properties?status=pending_approval',
            value: count('pending_approval'),
            icon: Hourglass,
        },
        {
            label: 'Sign-ups this month',
            note: 'New properties added',
            href: '/admin/onboarding',
            value: latest?.signups,
            icon: ClipboardList,
        },
    ];
    return (
        <AppLayout
            title="Platform overview"
            description="Portfolio health, onboarding progress and commissions at a glance."
            actions={
                <Link href="/admin/properties" className={buttonVariants({ size: 'lg' }) + ' sm:h-10'}>
                    Browse properties <ArrowRight />
                </Link>
            }
        >
            <Head title="Platform dashboard" />
            {todo && todo.length > 0 && (
                <Card className="min-w-0 rounded-xl border-warning/40 bg-warning/5">
                    <DashboardCardHeader title="Needs attention" description="Work waiting for you" />
                    <CardContent className="flex flex-wrap gap-2 px-4 pb-4 sm:px-5 sm:pb-5">
                        {todo.map(({ label, href, count }) => (
                            <Link
                                key={label}
                                href={href}
                                className="flex items-center gap-2 rounded-lg border bg-card px-3 py-2 text-sm hover:bg-muted"
                            >
                                <span>{label}</span>
                                <strong className="tabular-nums">{count}</strong>
                                <ChevronRight aria-hidden className="size-4" />
                            </Link>
                        ))}
                    </CardContent>
                </Card>
            )}
            <Card className="min-w-0 rounded-xl">
                <div className="grid grid-cols-2 xl:grid-cols-4 [&>*]:border-b xl:[&>*]:border-b-0 xl:[&>*:not(:first-child)]:border-l [&>*:nth-child(even)]:border-l [&>*:nth-last-child(-n+2)]:border-b-0">
                    {metrics.map(({ label, note, href, value, icon: Icon }) => (
                        <Link
                            key={label}
                            href={href}
                            className="grid gap-4 p-4 transition-colors hover:bg-muted/40 focus-visible:outline-ring sm:p-5"
                        >
                            <div className="flex items-start justify-between gap-2">
                                <div className="grid gap-0.5">
                                    <h2 className="text-sm font-medium">{label}</h2>
                                    <p className="text-xs text-muted-foreground">{note}</p>
                                </div>
                                <span className="grid size-10 shrink-0 place-items-center rounded-full bg-primary/10 text-primary">
                                    <Icon aria-hidden className="size-5" />
                                </span>
                            </div>
                            <p className="text-3xl font-semibold tracking-tight tabular-nums">{value ?? '—'}</p>
                        </Link>
                    ))}
                </div>
            </Card>
            <div className="grid min-w-0 items-stretch gap-3 xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                <div className="grid min-w-0">
                    <PropertyGrowth months={summary?.growth} />
                </div>
                <PropertyStatusChart counts={summary?.statuses} />
            </div>
            <div className="grid min-w-0 items-start gap-3 xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                <Card className="min-w-0 rounded-xl">
                    <DashboardCardHeader
                        title="Recent properties"
                        description="Latest changes across the platform"
                        href="/admin/properties"
                    />
                    <CardContent className="px-4 pb-4 sm:px-5 sm:pb-5">
                        {!summary && <p role="status">Loading recent properties…</p>}
                        {summary?.recent.length === 0 && <p>No properties yet.</p>}
                        {summary && summary.recent.length > 0 && (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead className="hidden sm:table-cell">Code</TableHead>
                                        <TableHead>Property</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead>Updated</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {summary.recent.map((row) => (
                                        <TableRow key={row.code}>
                                            <TableCell className="hidden font-mono sm:table-cell">{row.code}</TableCell>
                                            <TableCell>
                                                <Link
                                                    href={`/admin/properties?search=${row.code}`}
                                                    className="font-medium text-primary hover:underline"
                                                >
                                                    {row.name}
                                                </Link>
                                                <span className="block font-mono text-xs text-muted-foreground sm:hidden">
                                                    {row.code}
                                                </span>
                                            </TableCell>
                                            <TableCell>
                                                <PropertyStatus status={row.status} />
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                {new Date(row.changed_at).toLocaleDateString('en-MY', {
                                                    timeZone: 'Asia/Kuala_Lumpur',
                                                })}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
                <FinanceSummary commissions={summary?.commissions} payouts={summary?.payouts} />
            </div>
        </AppLayout>
    );
}
