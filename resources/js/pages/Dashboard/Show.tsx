import { Deferred, Head, Link } from '@inertiajs/react';
import { AlertTriangle, CalendarDays, Plus } from 'lucide-react';

import {
    DashboardPerformance,
    PerformanceSkeleton,
    type PerformanceData,
} from '@/components/pms/dashboard/dashboard-performance';
import { DashboardToday, type TodayDashboard } from '@/components/pms/dashboard/dashboard-today';
import { buttonVariants } from '@/components/ui/button';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type CommonProps = {
    tabs?: EnumOption[];
    canRunAudit: boolean;
    currency: string;
    dashboardUrl: string;
    nightAuditUrl: string;
};

type Props = CommonProps &
    (
        | {
              tab: 'today';
              dashboard: TodayDashboard;
              canManage: boolean;
              createUrl: string;
              calendarUrl: string;
              staysUrl: string;
          }
        | { tab: 'performance'; alert: TodayDashboard['alert']; performance?: PerformanceData }
    );

export default function DashboardShow(props: Props) {
    const { tab, tabs, canRunAudit, dashboardUrl, nightAuditUrl } = props;
    const alert = tab === 'today' ? props.dashboard.alert : props.alert;

    return (
        <AppLayout
            title="Dashboard"
            actions={
                <>
                    {tab === 'today' && props.canManage && (
                        <Link href={props.createUrl} className={buttonVariants({ size: 'sm' })}>
                            <Plus className="size-4" aria-hidden="true" />
                            New booking
                        </Link>
                    )}
                    {tab === 'today' && (
                        <Link href={props.calendarUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            <CalendarDays className="size-4" aria-hidden="true" />
                            Calendar
                        </Link>
                    )}
                    {canRunAudit && (
                        <Link href={nightAuditUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            Night audit
                        </Link>
                    )}
                </>
            }
        >
            <Head title="Dashboard" />

            {tabs && (
                <nav aria-label="Dashboard views" className="flex gap-2">
                    {tabs.map(({ value, label }) => (
                        <Link
                            key={value}
                            href={`${dashboardUrl}?tab=${value}`}
                            aria-current={tab === value ? 'page' : undefined}
                            className={buttonVariants({ size: 'sm', variant: tab === value ? 'secondary' : 'ghost' })}
                        >
                            {label}
                        </Link>
                    ))}
                </nav>
            )}

            {alert && (
                <div
                    role="alert"
                    className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm"
                >
                    <div className="flex items-center gap-2">
                        <AlertTriangle className="size-4 shrink-0 text-warning" aria-hidden="true" />
                        <span>{alert.message}</span>
                    </div>
                    {canRunAudit && (
                        <Link href={alert.url} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            Open audit
                        </Link>
                    )}
                </div>
            )}

            {tab === 'today' ? (
                <DashboardToday dashboard={props.dashboard} staysUrl={props.staysUrl} />
            ) : (
                <Deferred data="performance" fallback={<PerformanceSkeleton />}>
                    {({ reloading }) =>
                        props.performance && (
                            <DashboardPerformance
                                data={props.performance}
                                currency={props.currency}
                                dashboardUrl={dashboardUrl}
                                reloading={reloading}
                            />
                        )
                    }
                </Deferred>
            )}
        </AppLayout>
    );
}
