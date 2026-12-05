import { Head, router } from '@inertiajs/react';
import { Download } from 'lucide-react';
import { useState } from 'react';

import { downloadReportCsv, ReportNav } from '@/components/pms/reports/report-nav';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type StayRow = {
    stayId: number;
    stayReference: string;
    unitName: string;
    unitTypeName: string;
    guestName: string;
    nationality: string;
    documentNumber: string;
    arrivalDate: string;
    departureDate: string;
    taxName: string;
    postingsCount: number;
    amount: string;
};

type UnitSummary = {
    unitName: string;
    unitTypeName: string;
    staysCount: number;
    amount: string;
};

type Props = {
    report: {
        from: string;
        to: string;
        currency: string;
        timeZone: string;
        documentsMasked: boolean;
        totalStays: number;
        totalAmount: string;
        byUnit: UnitSummary[];
        rows: StayRow[];
    };
    baseUrl: string;
};

export default function TourismTaxReport({ report, baseUrl }: Props) {
    const [from, setFrom] = useState(report.from);
    const [to, setTo] = useState(report.to);
    const [exporting, setExporting] = useState(false);

    const apply = (e: React.FormEvent) => {
        e.preventDefault();
        router.get(`${baseUrl}/tourism-tax`, { from, to }, { preserveState: true, preserveScroll: true });
    };

    const handleExport = async () => {
        setExporting(true);
        try {
            await downloadReportCsv(`${baseUrl}/tourism-tax/export`, { from, to }, `tourism-tax-${from}-to-${to}.csv`);
        } finally {
            setExporting(false);
        }
    };

    return (
        <AppLayout
            title="Tourism tax report"
            actions={
                <Button size="sm" onClick={handleExport} loading={exporting}>
                    <Download className="size-3.5" aria-hidden="true" />
                    Export CSV
                </Button>
            }
        >
            <Head title="Tourism tax report" />
            <ReportNav baseUrl={baseUrl} active="tourism-tax" />

            <div className="grid gap-4 sm:grid-cols-2">
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Total tourism tax collected ({report.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{report.totalAmount}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Stays with tourism tax postings</CardDescription>
                        <CardTitle className="tabular-nums">{report.totalStays}</CardTitle>
                    </CardHeader>
                </Card>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Posted tourism tax</CardTitle>
                    <CardDescription>
                        Net of reversals from posted foreign-guest tax folio lines ({report.from} to {report.to}).
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <form onSubmit={apply} className="flex flex-wrap items-end gap-3">
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="ttx-from">From</Label>
                            <Input
                                id="ttx-from"
                                type="date"
                                value={from}
                                onChange={(e) => setFrom(e.target.value)}
                                className="tabular-nums"
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="ttx-to">To</Label>
                            <Input
                                id="ttx-to"
                                type="date"
                                value={to}
                                onChange={(e) => setTo(e.target.value)}
                                className="tabular-nums"
                                required
                            />
                        </div>
                        <Button type="submit" size="sm" variant="outline">
                            Apply
                        </Button>
                    </form>

                    {report.byUnit.length > 0 && (
                        <div tabIndex={0} role="region" aria-label="Tourism tax by unit" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Unit</TableHead>
                                        <TableHead className="text-right">Stays</TableHead>
                                        <TableHead className="text-right">Net tax ({report.currency})</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {report.byUnit.map((u) => (
                                        <TableRow key={u.unitName}>
                                            <TableCell>
                                                <span className="font-medium">{u.unitName}</span>
                                                {u.unitTypeName && (
                                                    <span className="text-muted-foreground"> · {u.unitTypeName}</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{u.staysCount}</TableCell>
                                            <TableCell className="text-right font-medium tabular-nums">
                                                {u.amount}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}

                    {report.rows.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No tourism tax postings in this period.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Tourism tax by stay" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Stay</TableHead>
                                        <TableHead>Guest</TableHead>
                                        <TableHead>Document</TableHead>
                                        <TableHead>Tax</TableHead>
                                        <TableHead className="text-right">Net amount ({report.currency})</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {report.rows.map((r) => (
                                        <TableRow key={`${r.stayId}-${r.taxName}`}>
                                            <TableCell>
                                                <div className="font-medium tabular-nums">{r.stayReference}</div>
                                                <div className="text-xs text-muted-foreground">{r.unitName}</div>
                                            </TableCell>
                                            <TableCell>
                                                <div className="font-medium">{r.guestName}</div>
                                                <div className="text-xs text-muted-foreground">{r.nationality}</div>
                                            </TableCell>
                                            <TableCell className="font-mono text-xs tabular-nums">
                                                {r.documentNumber || '—'}
                                            </TableCell>
                                            <TableCell>{r.taxName}</TableCell>
                                            <TableCell className="text-right font-medium tabular-nums">
                                                {r.amount}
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
