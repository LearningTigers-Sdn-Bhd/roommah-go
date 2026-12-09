import type { LucideIcon } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export type TrendPoint = { label: string; previousLabel: string };

type MetricPoint = TrendPoint & { current: string | null; previous: string | null };

export function MetricTrend({ label, unit, points }: { label: string; unit: string; points: MetricPoint[] }) {
    const values = points.flatMap((point) => [Number(point.current), Number(point.previous)]);
    const high = Math.max(0, ...values);
    const low = Math.min(0, ...values);
    const step = 420 / Math.max(1, points.length);
    const y = (value: number) => 8 + (high - value) * (76 / (high - low || 1));
    const zero = y(0);
    const compared = points.some((point) => point.previous !== null);

    return (
        <figure className="flex flex-col gap-2">
            <svg
                role="img"
                aria-label={`${label} over the selected period`}
                viewBox="0 0 420 92"
                className="h-28 w-full"
            >
                <line x1={0} x2={420} y1={zero} y2={zero} className="stroke-border" />
                {points.map((point, index) => (
                    <g key={point.label} transform={`translate(${index * step} 0)`}>
                        {(
                            [
                                [point.current, point.label, 'fill-primary'],
                                [point.previous, point.previousLabel, 'fill-muted-foreground/40'],
                            ] as const
                        ).map(
                            ([value, date, fill], series) =>
                                value !== null && (
                                    <rect
                                        key={series}
                                        x={step * (series === 0 ? 0.1 : 0.52)}
                                        width={step * 0.38}
                                        y={Math.min(zero, y(Number(value)))}
                                        height={Math.max(1, Math.abs(zero - y(Number(value))))}
                                        rx={1}
                                        className={fill}
                                    >
                                        <title>
                                            {date}: {unit === '%' ? `${value}%` : `${unit} ${value}`}
                                        </title>
                                    </rect>
                                ),
                        )}
                    </g>
                ))}
            </svg>
            <figcaption className="flex justify-between gap-2 text-xs text-muted-foreground">
                <span>{points[0]?.label}</span>
                {compared && <span>Current · Previous</span>}
                <span>{points.at(-1)?.label}</span>
            </figcaption>
        </figure>
    );
}

export type MixRow = {
    key: string;
    name: string;
    nights: number;
    amount: string;
    share: number;
    companies: { id: number; name: string; nights: number }[] | null;
};

const mixColor = (index: number) => `var(--color-category-${(index % 12) + 1})`;

export function ChannelMix({
    title,
    icon: Icon,
    rows,
    nights,
    currency,
}: {
    title: string;
    icon: LucideIcon;
    rows: MixRow[];
    nights: number;
    currency: string;
}) {
    let angle = 0;
    const segments = rows.map((row, index) => {
        const start = angle;
        angle += (row.nights * 360) / nights;
        return `${mixColor(index)} ${start}deg ${angle}deg`;
    });

    return (
        <Card className="min-w-0">
            <CardHeader>
                <CardTitle className="flex items-center gap-2">
                    <Icon className="size-4 text-primary" />
                    {title}
                </CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                {nights > 0 ? (
                    <>
                        <div
                            className="mx-auto grid size-32 place-items-center rounded-full"
                            style={{ background: `conic-gradient(${segments.join(', ')})` }}
                        >
                            <span className="grid size-24 place-content-center rounded-full bg-card text-center tabular-nums">
                                <span className="text-xl font-semibold">{nights}</span>
                                <span className="text-xs text-muted-foreground">nights</span>
                            </span>
                        </div>
                        <ul className="flex flex-col gap-2">
                            {rows.map((row, index) => (
                                <li key={row.key} className="text-sm" title={`${row.name} · ${currency} ${row.amount}`}>
                                    <div className="flex items-center gap-2">
                                        <span
                                            className="size-2 shrink-0 rounded-full"
                                            style={{ backgroundColor: mixColor(index) }}
                                            aria-hidden="true"
                                        />
                                        <span className="flex-1">{row.name}</span>
                                        <span className="text-muted-foreground tabular-nums">{row.nights}</span>
                                        <span className="w-10 text-right tabular-nums">{row.share}%</span>
                                    </div>
                                    {row.companies && row.companies.length > 0 && (
                                        <details className="pl-4 text-xs text-muted-foreground">
                                            <summary className="cursor-pointer">Companies</summary>
                                            <ul className="flex flex-col gap-1 py-1 pl-3">
                                                {row.companies.map((company) => (
                                                    <li key={company.id}>
                                                        {company.name} · {company.nights} nights
                                                    </li>
                                                ))}
                                            </ul>
                                        </details>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </>
                ) : (
                    <p className="text-sm text-muted-foreground">No nights in this period</p>
                )}
            </CardContent>
        </Card>
    );
}
