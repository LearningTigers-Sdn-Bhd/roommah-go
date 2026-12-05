import { Head, router } from '@inertiajs/react';
import { Download } from 'lucide-react';
import { useState } from 'react';

import { downloadReportCsv, ReportNav } from '@/components/pms/reports/report-nav';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type PoliceRow = {
    stayId: number;
    stayReference: string;
    unitName: string;
    guestName: string;
    nationality: string;
    documentType: string;
    documentNumber: string;
    issuingCountry: string;
    dateOfBirth: string;
    gender: string;
    phone: string;
    email: string;
    address: string;
    arrivalDate: string;
    departureDate: string;
    checkedInAt: string;
    checkedOutAt: string;
    statusLabel: string;
};

type Props = {
    report: {
        from: string;
        to: string;
        foreignOnly: boolean;
        timeZone: string;
        documentsMasked: boolean;
        rows: PoliceRow[];
    };
    baseUrl: string;
};

export default function PoliceReport({ report, baseUrl }: Props) {
    const [from, setFrom] = useState(report.from);
    const [to, setTo] = useState(report.to);
    const [foreignOnly, setForeignOnly] = useState(report.foreignOnly);
    const [exporting, setExporting] = useState(false);

    const apply = (e: React.FormEvent) => {
        e.preventDefault();
        router.get(
            `${baseUrl}/police`,
            { from, to, ...(foreignOnly ? { foreign: '1' } : {}) },
            { preserveState: true, preserveScroll: true },
        );
    };

    const handleExport = async () => {
        setExporting(true);
        try {
            await downloadReportCsv(
                `${baseUrl}/police/export`,
                { from, to, foreign: foreignOnly ? '1' : '0' },
                `police-register-${from}-to-${to}.csv`,
            );
        } finally {
            setExporting(false);
        }
    };

    return (
        <AppLayout
            title="Police / guest register"
            actions={
                <Button size="sm" onClick={handleExport} loading={exporting}>
                    <Download className="size-3.5" aria-hidden="true" />
                    Export CSV
                </Button>
            }
        >
            <Head title="Police / guest register" />
            <ReportNav baseUrl={baseUrl} active="police" />

            <Card>
                <CardHeader>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <CardTitle>Guest register</CardTitle>
                            <CardDescription>
                                Checked-in and checked-out guests ({report.timeZone}).{' '}
                                {report.documentsMasked
                                    ? 'Document numbers are masked without document permission.'
                                    : 'Full document numbers shown; every export is audited.'}
                            </CardDescription>
                        </div>
                        <Badge variant="outline">{report.rows.length} rows</Badge>
                    </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <form onSubmit={apply} className="flex flex-wrap items-end gap-3">
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="police-from">From</Label>
                            <Input
                                id="police-from"
                                type="date"
                                value={from}
                                onChange={(e) => setFrom(e.target.value)}
                                className="tabular-nums"
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="police-to">To</Label>
                            <Input
                                id="police-to"
                                type="date"
                                value={to}
                                onChange={(e) => setTo(e.target.value)}
                                className="tabular-nums"
                                required
                            />
                        </div>
                        <label className="flex h-9 items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                className="size-4 accent-primary"
                                checked={foreignOnly}
                                onChange={(e) => setForeignOnly(e.target.checked)}
                            />
                            <span>Foreign guests only</span>
                        </label>
                        <Button type="submit" size="sm" variant="outline">
                            Apply
                        </Button>
                    </form>

                    {report.rows.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No checked-in or checked-out guests found.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Police register table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Guest</TableHead>
                                        <TableHead>Nationality</TableHead>
                                        <TableHead>Document</TableHead>
                                        <TableHead>Unit / Stay</TableHead>
                                        <TableHead>Dates</TableHead>
                                        <TableHead>Check-in / out</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {report.rows.map((r, idx) => (
                                        <TableRow key={`${r.stayId}-${idx}`}>
                                            <TableCell>
                                                <div className="font-medium">{r.guestName}</div>
                                                <div className="text-xs text-muted-foreground">
                                                    {[r.phone, r.email].filter(Boolean).join(' · ')}
                                                </div>
                                            </TableCell>
                                            <TableCell>{r.nationality || '—'}</TableCell>
                                            <TableCell className="tabular-nums">
                                                {r.documentNumber ? (
                                                    <>
                                                        <div className="font-mono text-xs">{r.documentNumber}</div>
                                                        <div className="text-xs text-muted-foreground">
                                                            {r.documentType}
                                                        </div>
                                                    </>
                                                ) : (
                                                    '—'
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                <div className="font-medium">{r.unitName || 'Unassigned'}</div>
                                                <div className="text-xs text-muted-foreground tabular-nums">
                                                    {r.stayReference}
                                                </div>
                                            </TableCell>
                                            <TableCell className="tabular-nums text-xs">
                                                {r.arrivalDate} → {r.departureDate}
                                            </TableCell>
                                            <TableCell className="tabular-nums text-xs">
                                                <div>In: {r.checkedInAt || '—'}</div>
                                                <div>Out: {r.checkedOutAt || '—'}</div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
