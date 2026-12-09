import { Link, router } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type PerformancePeriod = {
    presets: EnumOption[];
    preset: string;
    month: string;
    firstMonth: string;
    lastMonth: string;
    from: string;
    to: string;
    previousFrom: string;
    previousTo: string;
};

const fullDate = new Intl.DateTimeFormat('en-MY', { dateStyle: 'medium', timeZone: 'UTC' });
const monthDate = new Intl.DateTimeFormat('en-MY', { month: 'long', year: 'numeric', timeZone: 'UTC' });

export function PerformancePeriodControls({
    period,
    performanceUrl,
    hasComparison,
}: {
    period: PerformancePeriod;
    performanceUrl: string;
    hasComparison: boolean;
}) {
    return (
        <>
            <div className="flex flex-wrap items-center gap-2">
                <nav className="flex flex-nowrap gap-1 overflow-x-auto" aria-label="Performance period">
                    {period.presets.map((preset) => (
                        <Link
                            key={preset.value}
                            href={`${performanceUrl}&period=${preset.value}`}
                            only={['performance']}
                            preserveScroll
                            aria-current={period.preset === preset.value ? 'page' : undefined}
                            className={buttonVariants({
                                size: 'sm',
                                variant: period.preset === preset.value ? 'secondary' : 'ghost',
                            })}
                        >
                            {preset.label}
                        </Link>
                    ))}
                </nav>
                <MonthPicker period={period} performanceUrl={performanceUrl} />
            </div>
            <p className="text-sm text-muted-foreground">
                {dateRange(period.from, period.to)}
                {hasComparison && ` · compared with ${dateRange(period.previousFrom, period.previousTo)}`}
            </p>
        </>
    );
}

function MonthPicker({ period, performanceUrl }: { period: PerformancePeriod; performanceUrl: string }) {
    if (!period.firstMonth) return null;
    const months = [];
    const first = new Date(`${period.firstMonth}-01T00:00:00Z`);
    for (
        const date = new Date(`${period.lastMonth}-01T00:00:00Z`);
        date >= first;
        date.setUTCMonth(date.getUTCMonth() - 1)
    ) {
        months.push({ value: date.toISOString().slice(0, 7), label: monthDate.format(date) });
    }
    return (
        <Select
            items={months}
            value={period.month || null}
            onValueChange={(month) => {
                if (month)
                    router.get(`${performanceUrl}&month=${month}`, {}, { only: ['performance'], preserveScroll: true });
            }}
        >
            <SelectTrigger aria-label="Choose a past month">
                <SelectValue placeholder="Month" />
            </SelectTrigger>
            <SelectContent>
                {months.map((month) => (
                    <SelectItem key={month.value} value={month.value}>
                        {month.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    );
}

function dateRange(from: string, to: string) {
    return `${fullDate.format(new Date(from))} – ${fullDate.format(new Date(to))}`;
}
