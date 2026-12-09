import { Form, Head, Link } from '@inertiajs/react';

import {
    FacilityBookingsFilterInputs,
    FacilityBookingsTabs,
    facilityReportPayload,
    type FacilityReportMeta,
} from '@/components/pms/reports/facility-bookings-controls';
import { ReportDownloads } from '@/components/pms/reports/report-downloads';
import { type DatePreset, ReportPresets } from '@/components/pms/reports/report-presets';
import { type Chart, ReportCharts } from '@/components/pms/reports/report-charts';
import { type ReportSection, ReportTable } from '@/components/pms/reports/report-table';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Filters = {
    tab?: string;
    market_segment: boolean;
    sales_person: boolean;
    from: string;
    to: string;
    group: string;
    code: string;
    search: string;
    staff: number;
    refunds: boolean;
};
type Report = { key: string; title: string; category: string; days: number; codeFilter: boolean };

type Props = {
    result: { report: Report; filters: Filters; sections: ReportSection[]; charts?: Chart[] };
    baseUrl: string;
    propertyName: string;
    page: number;
    pages: number;
    print: boolean;
    presets?: DatePreset[];
    facilityReport?: FacilityReportMeta;
};

export default function ReportPage({
    result,
    baseUrl,
    propertyName,
    page,
    pages,
    print,
    presets,
    facilityReport,
}: Props) {
    const { report, filters, sections, charts } = result;
    const path = `${baseUrl}/${report.key}`;
    const search = new URLSearchParams({ from: filters.from, to: filters.to });
    if (filters.group) search.set('group', filters.group);
    if (filters.code) search.set('code', filters.code);
    if (filters.search) search.set('search', filters.search);
    if (filters.staff) search.set('staff', String(filters.staff));
    if (filters.refunds) search.set('refunds', 'true');
    if (filters.market_segment) search.set('market_segment', 'true');
    if (filters.sales_person) search.set('sales_person', 'true');
    if (filters.tab) search.set('tab', filters.tab);
    if (facilityReport?.tab && facilityReport.tab !== 'all') search.set('tab', facilityReport.tab);
    if (facilityReport?.facilities) search.set('facilities', facilityReport.facilities);
    if (facilityReport?.statuses?.length) search.set('statuses', facilityReport.statuses.join(','));
    const filterQuery = search.toString();
    const content = (
        <div className="flex flex-col gap-4">
            <p className="text-sm text-muted-foreground tabular-nums">
                {propertyName} · {filters.from}
                {filters.from !== filters.to && ` to ${filters.to}`}
            </p>
            {!print && charts && <ReportCharts charts={charts} />}
            {sections.map((section, i) => (
                <ReportTable key={section.title || i} section={section} />
            ))}
        </div>
    );
    if (print) {
        return (
            <main className="mx-auto flex max-w-7xl flex-col gap-4 p-6">
                <Head title={report.title} />
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h1 className="text-2xl font-semibold">{report.title}</h1>
                    <Button variant="outline" className="print:hidden" onClick={() => window.print()}>
                        Print
                    </Button>
                </div>
                {content}
            </main>
        );
    }
    return (
        <AppLayout
            title={report.title}
            actions={
                <>
                    {filters.tab !== 'overview' && (
                        <ReportDownloads
                            url={`${path}/export`}
                            payload={facilityReportPayload(filters, facilityReport)}
                            name={report.key}
                        />
                    )}
                    <Link
                        href={`${path}?${filterQuery}&print=true`}
                        className={buttonVariants({ variant: 'outline', size: 'sm' })}
                    >
                        Print view
                    </Link>
                </>
            }
        >
            <Head title={report.title} />
            <Link className="w-fit text-sm text-primary underline underline-offset-4" href={baseUrl}>
                All reports
            </Link>
            {filters.tab && <RoomsOnBooksTabs path={path} filters={filters} />}
            {facilityReport && (
                <FacilityBookingsTabs path={path} from={filters.from} to={filters.to} meta={facilityReport} />
            )}
            {presets && presets.length > 0 && (
                <ReportPresets presets={presets} path={path} from={filters.from} to={filters.to} />
            )}
            <ReportFilters report={report} filters={filters} path={path} facilityReport={facilityReport} />
            {content}
            {pages > 1 && (
                <nav aria-label="Report pages" className="flex items-center gap-3">
                    {page > 1 && (
                        <Link
                            href={`${path}?${filterQuery}&page=${page - 1}`}
                            className={buttonVariants({ variant: 'outline', size: 'sm' })}
                        >
                            Previous
                        </Link>
                    )}
                    <span className="text-sm tabular-nums">
                        Page {page} of {pages}
                    </span>
                    {page < pages && (
                        <Link
                            href={`${path}?${filterQuery}&page=${page + 1}`}
                            className={buttonVariants({ variant: 'outline', size: 'sm' })}
                        >
                            Next
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}

function RoomsOnBooksTabs({ path, filters }: { path: string; filters: Filters }) {
    return (
        <nav aria-label="Rooms on books" className="flex flex-wrap gap-2">
            {[
                ['overview', 'Overview'],
                ['on-the-books', 'On the books'],
                ['changes', 'Changes'],
            ].map(([tab, label]) => {
                const query = new URLSearchParams({ tab });
                if ((tab === 'on-the-books') === (filters.tab === 'on-the-books')) {
                    query.set('from', filters.from);
                    query.set('to', filters.to);
                }
                return (
                    <Link
                        key={tab}
                        href={`${path}?${query.toString()}`}
                        aria-current={filters.tab === tab ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: filters.tab === tab ? 'secondary' : 'ghost' })}
                    >
                        {label}
                    </Link>
                );
            })}
        </nav>
    );
}

function ReportFilters({
    report,
    filters,
    path,
    facilityReport,
}: {
    report: Report;
    filters: Filters;
    path: string;
    facilityReport?: FacilityReportMeta;
}) {
    const payments = report.key === 'payments';
    const performance = report.key === 'booking-performance';
    const grouping = performance
        ? [
              { value: 'source', label: 'Booking source' },
              { value: 'market-segment', label: 'Market segment' },
              { value: 'sales-person', label: 'Sales person' },
          ]
        : payments
          ? [
                { value: 'method', label: 'By method' },
                { value: 'staff', label: 'By staff' },
            ]
          : [
                { value: 'day', label: 'By day' },
                { value: 'month', label: 'By month' },
            ];
    return (
        <Form method="get" action={path} className="flex flex-wrap items-end gap-3">
            {({ errors, processing }) => (
                <>
                    {filters.tab && <input type="hidden" name="tab" value={filters.tab} />}
                    {facilityReport && <FacilityBookingsFilterInputs meta={facilityReport} />}
                    <div className="flex flex-col gap-1">
                        <Label htmlFor="report-from">{report.days === 1 ? 'Date' : 'From'}</Label>
                        <Input id="report-from" name="from" type="date" defaultValue={filters.from} required />
                    </div>
                    {report.days !== 1 && (
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="report-to">To</Label>
                            <Input id="report-to" name="to" type="date" defaultValue={filters.to} required />
                        </div>
                    )}
                    {report.codeFilter && (
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="report-code">Transaction code</Label>
                            <Input id="report-code" name="code" defaultValue={filters.code} />
                        </div>
                    )}
                    {report.key === 'activity-log' && (
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="report-search">Event</Label>
                            <Input id="report-search" name="search" defaultValue={filters.search} />
                        </div>
                    )}
                    {(performance || payments || ['revenue', 'daily-revenue', 'tax'].includes(report.key)) && (
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="report-group">Group totals</Label>
                            <Select name="group" items={grouping} defaultValue={filters.group || grouping[0].value}>
                                <SelectTrigger id="report-group">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {grouping.map((option) => (
                                        <SelectItem key={option.value} value={option.value}>
                                            {option.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                    )}
                    {payments && (
                        <Label className="flex min-h-8 items-center gap-2">
                            <input type="checkbox" name="refunds" value="true" defaultChecked={filters.refunds} />{' '}
                            Refunds only
                        </Label>
                    )}
                    {report.key === 'arrivals' && (
                        <>
                            <Label className="flex min-h-8 items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="market_segment"
                                    value="true"
                                    defaultChecked={filters.market_segment}
                                />
                                Include market segment
                            </Label>
                            <Label className="flex min-h-8 items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="sales_person"
                                    value="true"
                                    defaultChecked={filters.sales_person}
                                />
                                Include sales person
                            </Label>
                        </>
                    )}
                    <Button type="submit" size="sm" loading={processing}>
                        Apply
                    </Button>
                    {errors.from && (
                        <p role="alert" className="w-full text-sm text-destructive">
                            {errors.from}
                        </p>
                    )}
                </>
            )}
        </Form>
    );
}
