import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import {
    GroupFilters,
    type GroupProperty,
    type GroupQuery,
    type GroupReport,
} from '@/components/pms/group/group-filters';
import { GroupTimeline, type TimelineData } from '@/components/pms/group/group-timeline';
import { type GroupBooking, ReservationPeek } from '@/components/pms/group/reservation-peek';
import { ReportCharts, type Chart } from '@/components/pms/reports/report-charts';
import { ReportDownloads } from '@/components/pms/reports/report-downloads';
import { type ReportSection, ReportTable } from '@/components/pms/reports/report-table';
import { Button, buttonVariants } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Reservation = GroupBooking & {
    propertyName: string;
    currency: string;
    guest: string;
    arrival: string;
    departure: string;
    unit: string;
    guests: number;
    status: string;
    source: string;
    roomTotal: string;
    balance: string;
};

type Props = {
    group: { id: number; name: string };
    properties: GroupProperty[];
    propertyOptions: GroupProperty[];
    navigation: { label: string; href: string }[];
    query: GroupQuery;
    surface: string;
    title: string;
    sections: ReportSection[] | null;
    timeline: TimelineData[] | null;
    reservations: Reservation[] | null;
    reports: GroupReport[];
    more: boolean;
};

export default function GroupPage({
    group,
    properties,
    propertyOptions,
    navigation,
    query,
    surface,
    title,
    sections,
    timeline,
    reservations,
    reports,
    more,
}: Props) {
    const [selected, setSelected] = useState<GroupBooking>();
    const base = `/g/${group.id}`;
    const path = `${base}/${surface}`;
    const search = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
        if (value && key !== 'page') search.set(key, String(value));
    }
    const charts = sections ? groupCharts(surface, query.tab, sections) : [];
    const exportable = ['forecast', 'reports', 'property-reports', 'reservations'].includes(surface);
    return (
        <AppLayout
            title={title}
            actions={
                exportable && (
                    <ReportDownloads url={`${path}/export?${search}`} payload={{}} name={`group-${surface}`} />
                )
            }
        >
            <Head title={`${group.name} · ${title}`} />
            <p className="text-sm text-muted-foreground">{group.name} · All properties</p>
            <nav aria-label="Group navigation" className="flex flex-wrap gap-2">
                {navigation.map((item) => (
                    <Link
                        key={item.href}
                        href={item.href}
                        aria-current={item.href === path ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: item.href === path ? 'secondary' : 'ghost' })}
                    >
                        {item.label}
                    </Link>
                ))}
            </nav>
            {surface !== 'dashboard' && (
                <GroupFilters
                    path={path}
                    surface={surface}
                    query={query}
                    properties={propertyOptions}
                    reports={reports}
                />
            )}
            {charts.length > 0 && <ReportCharts charts={charts} />}
            {sections?.map((section, index) => (
                <ReportTable key={`${section.title}-${index}`} section={section} />
            ))}
            {timeline && <GroupTimeline timeline={timeline} onOpen={setSelected} />}
            {reservations && <ReservationTable rows={reservations} onOpen={setSelected} />}
            {properties.length === 0 && (
                <p className="text-sm text-muted-foreground">No properties are available for this view.</p>
            )}
            {surface === 'reservations' && (query.page > 1 || more) && (
                <nav className="flex gap-2" aria-label="Reservation pages">
                    {query.page > 1 && (
                        <Link
                            href={`${path}?${search}&page=${query.page - 1}`}
                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                        >
                            Previous
                        </Link>
                    )}
                    {more && (
                        <Link
                            href={`${path}?${search}&page=${query.page + 1}`}
                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                        >
                            Next
                        </Link>
                    )}
                </nav>
            )}
            {selected && (
                <ReservationPeek
                    key={`${selected.propertyCode}/${selected.id}`}
                    base={base}
                    selection={selected}
                    onClose={() => setSelected(undefined)}
                />
            )}
        </AppLayout>
    );
}

function ReservationTable({ rows, onOpen }: { rows: Reservation[]; onOpen: (stay: GroupBooking) => void }) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    {[
                        'Reservation',
                        'Guest',
                        'Stay',
                        'Unit',
                        'Guests',
                        'Status',
                        'Source',
                        'Room total',
                        'Balance',
                    ].map((label) => (
                        <TableHead key={label} scope="col">
                            {label}
                        </TableHead>
                    ))}
                </TableRow>
            </TableHeader>
            <TableBody>
                {rows.map((row, index) => (
                    <ReservationRow
                        key={row.id}
                        row={row}
                        showProperty={row.propertyCode !== rows[index - 1]?.propertyCode}
                        onOpen={onOpen}
                    />
                ))}
                {rows.length === 0 && (
                    <TableRow>
                        <TableCell colSpan={9}>No matching reservations.</TableCell>
                    </TableRow>
                )}
            </TableBody>
        </Table>
    );
}

function ReservationRow({
    row,
    showProperty,
    onOpen,
}: {
    row: Reservation;
    showProperty: boolean;
    onOpen: (stay: GroupBooking) => void;
}) {
    return (
        <>
            {showProperty && (
                <TableRow>
                    <TableHead scope="rowgroup" colSpan={9}>
                        {row.propertyName}
                    </TableHead>
                </TableRow>
            )}
            <TableRow>
                <TableCell>
                    <Button size="sm" variant="ghost" onClick={() => onOpen(row)}>
                        {row.reference}
                    </Button>
                </TableCell>
                <TableCell>{row.guest || '—'}</TableCell>
                <TableCell className="tabular-nums">
                    {row.arrival} to {row.departure}
                </TableCell>
                <TableCell>{row.unit}</TableCell>
                <TableCell className="tabular-nums">{row.guests}</TableCell>
                <TableCell className="capitalize">{row.status.replaceAll('_', ' ')}</TableCell>
                <TableCell>{row.source}</TableCell>
                <TableCell className="tabular-nums">
                    {row.currency} {row.roomTotal}
                </TableCell>
                <TableCell className="tabular-nums">
                    {row.currency} {row.balance}
                </TableCell>
            </TableRow>
        </>
    );
}

function groupCharts(surface: string, tab: string, sections: ReportSection[]): Chart[] {
    if (surface === 'forecast' || surface === 'dashboard') {
        const forecast = sections.findLast((section) => section.columns[0]?.label === 'Month');
        if (!forecast || forecast.rows.length === 0) return [];
        return [
            {
                title: 'Occupancy outlook',
                unit: '%',
                points: forecast.rows.map((row) => ({
                    label: row[0],
                    value: row[4],
                    basis: row[1] === 'On the books' ? 'Forecast' : '',
                })),
            },
            {
                title: 'Occupancy last year',
                unit: '%',
                points: forecast.rows.filter((row) => row[5]).map((row) => ({ label: row[0], value: row[5] })),
            },
        ];
    }
    if (surface === 'reports' && tab === 'date' && sections[0]?.rows.length) {
        return [
            {
                title: 'Occupancy by date',
                unit: '%',
                points: sections[0].rows.map((row) => ({ label: row[0], value: row[4] })),
            },
        ];
    }
    return [];
}
