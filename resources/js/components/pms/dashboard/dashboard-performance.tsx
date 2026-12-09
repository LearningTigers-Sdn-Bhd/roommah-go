import { BedDouble, CalendarClock, Coins, Globe, Hourglass, Shapes, TrendingUp } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

import { ChannelMix, MetricTrend, type MixRow, type TrendPoint } from './performance-charts';
import { PerformancePeriodControls, type PerformancePeriod } from './performance-period';

const metrics = [
    { key: 'occupancy', label: 'Occupancy', Icon: BedDouble },
    { key: 'adr', label: 'ADR', Icon: Coins },
    { key: 'revpar', label: 'RevPAR', Icon: TrendingUp },
] as const;

type MetricKey = (typeof metrics)[number]['key'];
type Figures = Record<MetricKey, string | null>;

export type PerformanceData = {
    period: PerformancePeriod;
    figures: Figures;
    previous: Figures;
    change: Figures;
    trend: (TrendPoint & { current: Figures; previous: Figures })[];
    hasStays: boolean;
    channels: { nights: number; bySource: MixRow[]; byType: MixRow[] };
    leadTime: {
        units: number;
        average: string | null;
        previous: string | null;
        change: string | null;
        buckets: { label: string; units: number; share: number }[];
    };
};

export function DashboardPerformance({
    data,
    dashboardUrl,
    currency,
    reloading,
}: {
    data: PerformanceData;
    dashboardUrl: string;
    currency: string;
    reloading: boolean;
}) {
    const { period, figures, previous, change, channels, leadTime } = data;
    const performanceUrl = `${dashboardUrl}?tab=performance`;
    const hasComparison = Object.values(change).some((value) => value !== null) || leadTime.change !== null;

    return (
        <section aria-label="Performance" className="flex flex-col gap-4">
            <PerformancePeriodControls period={period} performanceUrl={performanceUrl} hasComparison={hasComparison} />
            <div className={`grid gap-4 xl:grid-cols-3 ${reloading ? 'opacity-60' : ''}`} aria-busy={reloading}>
                {metrics.map(({ key, label, Icon }) => {
                    const unit = key === 'occupancy' ? '%' : currency;
                    return (
                        <Card key={key} className="min-w-0">
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2">
                                    <Icon className="size-4 text-primary" />
                                    {label}
                                </CardTitle>
                                <div className="flex flex-wrap items-baseline gap-2">
                                    <span className="text-2xl tabular-nums">{formatFigure(figures[key], unit)}</span>
                                    <Change value={change[key]} unit={key === 'occupancy' ? 'pt' : '%'} />
                                </div>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-2">
                                {figures[key] === null ? (
                                    <p className="text-sm text-muted-foreground">
                                        {data.hasStays
                                            ? 'No night audit figures for this period'
                                            : 'No stays in this period'}
                                    </p>
                                ) : (
                                    <>
                                        {change[key] !== null && (
                                            <p className="text-xs text-muted-foreground">
                                                {formatFigure(previous[key], unit)} in the comparison period
                                            </p>
                                        )}
                                        <MetricTrend
                                            label={label}
                                            unit={unit}
                                            points={data.trend.map((point) => ({
                                                label: point.label,
                                                previousLabel: point.previousLabel,
                                                current: point.current[key],
                                                previous: point.previous[key],
                                            }))}
                                        />
                                    </>
                                )}
                            </CardContent>
                        </Card>
                    );
                })}
                <ChannelMix
                    title="Channel mix by source"
                    icon={Globe}
                    rows={channels.bySource}
                    nights={channels.nights}
                    currency={currency}
                />
                <ChannelMix
                    title="Channel mix by type"
                    icon={Shapes}
                    rows={channels.byType}
                    nights={channels.nights}
                    currency={currency}
                />
                <div className="flex flex-col gap-4">
                    <Card>
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2">
                                <CalendarClock className="size-4 text-primary" />
                                Lead time
                            </CardTitle>
                            <div className="flex items-baseline gap-2">
                                <span className="text-2xl tabular-nums">
                                    {leadTime.average === null ? 'No data' : `${leadTime.average} days`}
                                </span>
                                <Change value={leadTime.change} unit="days" />
                            </div>
                        </CardHeader>
                        <CardContent className="text-sm text-muted-foreground">
                            {leadTime.units > 0 ? `${leadTime.units} arrivals` : 'No eligible arrivals in this period'}
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2">
                                <Hourglass className="size-4 text-primary" />
                                How far ahead guests book
                            </CardTitle>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-2">
                            {leadTime.units > 0 ? (
                                leadTime.buckets.map((bucket) => (
                                    <div key={bucket.label} className="flex items-center gap-2 text-sm tabular-nums">
                                        <span className="w-20">{bucket.label}</span>
                                        <div className="h-2 flex-1 rounded-full bg-muted" aria-hidden="true">
                                            <div
                                                className="h-full rounded-full bg-primary"
                                                style={{ width: `${bucket.share}%` }}
                                            />
                                        </div>
                                        <span className="w-10 text-right">{bucket.share}%</span>
                                    </div>
                                ))
                            ) : (
                                <p className="text-sm text-muted-foreground">No eligible arrivals in this period</p>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>
        </section>
    );
}

function formatFigure(amount: string | null, unit: string) {
    if (amount === null) return 'No data';
    return unit === '%' ? `${amount}%` : `${unit} ${amount}`;
}

function Change({ value, unit }: { value: string | null; unit: string }) {
    if (value === null) return null;
    const sign = Number(value) > 0 ? '+' : '';
    return (
        <span className="rounded-md bg-muted px-2 py-0.5 text-xs tabular-nums">
            {sign}
            {value}
            {unit === '%' ? '%' : ` ${unit}`}
        </span>
    );
}

export function PerformanceSkeleton() {
    return (
        <div className="grid gap-4 xl:grid-cols-3" aria-label="Loading performance" aria-busy="true">
            {['occupancy', 'adr', 'revpar', 'source', 'type', 'lead'].map((key) => (
                <div key={key} className="h-44 rounded-lg bg-muted motion-safe:animate-pulse" />
            ))}
        </div>
    );
}
