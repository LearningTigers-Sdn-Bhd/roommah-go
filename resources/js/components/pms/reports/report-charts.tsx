import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export type Chart = {
    title: string;
    unit: string;
    points?: { label: string; value: string; basis?: string }[];
};

export function ReportCharts({ charts }: { charts: Chart[] }) {
    const [metric, setMetric] = useState(0);
    if (!charts.some((chart) => chart.points?.length)) return null;
    if (charts.length === 2) {
        return (
            <div className="grid gap-4 lg:grid-cols-2 print:hidden">
                {charts.map((chart) => (
                    <ChartCard key={chart.title} chart={chart} />
                ))}
            </div>
        );
    }
    return (
        <div className="flex flex-col gap-2 print:hidden">
            <div className="flex flex-wrap gap-2" role="group" aria-label="Chart metric">
                {charts.map((chart, index) => (
                    <Button
                        key={chart.title}
                        size="sm"
                        variant={metric === index ? 'default' : 'outline'}
                        aria-pressed={metric === index}
                        onClick={() => setMetric(index)}
                    >
                        {chart.title}
                    </Button>
                ))}
            </div>
            <ChartCard chart={charts[metric] ?? charts[0]} />
        </div>
    );
}

function ChartCard({ chart }: { chart: Chart }) {
    const points = chart.points ?? [];
    const width = Math.max(520, points.length * 18);
    const values = points.map((point) => Number(point.value));
    const low = Math.min(0, ...values);
    const high = Math.max(0, ...values);
    const y = (value: number) => 12 + (high - value) * (132 / (high - low || 1));
    const zero = y(0);
    const step = (width - 32) / Math.max(1, points.length);
    return (
        <Card className="min-w-0">
            <CardHeader>
                <CardTitle>
                    {chart.title} ({chart.unit})
                </CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
                <svg
                    role="img"
                    aria-label={`${chart.title} in ${chart.unit}`}
                    width={width}
                    height={172}
                    viewBox={`0 0 ${width} 172`}
                    className="max-w-none text-muted-foreground"
                >
                    <line x1={12} x2={width - 12} y1={zero} y2={zero} stroke="currentColor" />
                    {points.map((point, i) => {
                        const v = values[i];
                        const label = `${point.label}: ${point.value} ${chart.unit}${point.basis ? ` (${point.basis})` : ''}`;
                        const x = 16 + i * step;
                        return (
                            <g key={point.label}>
                                <rect
                                    x={x}
                                    y={Math.min(zero, y(v))}
                                    width={Math.max(2, step - 4)}
                                    height={Math.max(1, Math.abs(y(v) - zero))}
                                    rx={2}
                                    className={v < 0 ? 'fill-warning' : 'fill-chart-3'}
                                    opacity={point.basis === 'Forecast' ? 0.48 : 1}
                                >
                                    <title>{label}</title>
                                </rect>
                                {points.length <= 8 && (
                                    <text
                                        x={x + (step - 4) / 2}
                                        y={161}
                                        textAnchor="middle"
                                        fill="currentColor"
                                        fontSize={10}
                                    >
                                        {point.label}
                                    </text>
                                )}
                            </g>
                        );
                    })}
                </svg>
                {points.some((point) => point.basis === 'Forecast') && (
                    <p className="text-xs text-muted-foreground">Lighter bars show forecast dates.</p>
                )}
                {low < 0 && <p className="text-xs text-muted-foreground">Bars below zero include net corrections.</p>}
            </CardContent>
        </Card>
    );
}
