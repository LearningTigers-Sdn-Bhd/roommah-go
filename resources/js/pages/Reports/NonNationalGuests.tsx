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

type Row = {
    stayId: number;
    stayReference: string;
    unitName: string;
    guestName: string;
    nationality: string;
    documentType: string;
    documentNumber: string;
    arrivalDate: string;
    departureDate: string;
    nightsInRange: number;
    adults: number;
    children: number;
    tourismTax: string;
};

type Props = {
    report: {
        from: string;
        to: string;
        currency: string;
        timeZone: string;
        documentsMasked: boolean;
        missingNationalityCount: number;
        totalStays: number;
        totalNights: number;
        totalAdults: number;
        totalChildren: number;
        totalTourismTax: string;
        rows: Row[];
    };
    baseUrl: string;
};

export default function NonNationalGuestsReport({ report, baseUrl }: Props) {
    const [from, setFrom] = useState(report.from);
    const [to, setTo] = useState(report.to);
    const [exporting, setExporting] = useState(false);

    const apply = (e: React.FormEvent) => {
        e.preventDefault();
        router.get(`${baseUrl}/non-national-guests`, { from, to }, { preserveState: true, preserveScroll: true });
    };

    const handleExport = async () => {
        setExporting(true);
        try {
            await downloadReportCsv(
                `${baseUrl}/non-national-guests/export`,
                { from, to },
                `non-national-guests-${from}-to-${to}.csv`,
            );
        } finally {
            setExporting(false);
        }
    };

    return (
        <AppLayout
            title="Non-national guests"
            actions={
                <Button size="sm" onClick={handleExport} loading={exporting}>
                    <Download className="size-3.5" aria-hidden="true" />
                    Export CSV
                </Button>
            }
        >
            <Head title="Non-national guests report" />
            <ReportNav baseUrl={baseUrl} active="non-national-guests" />

            {report.missingNationalityCount > 0 && (
                <Card className="border-warning/40 bg-warning/5">
                    <CardContent className="py-3 text-sm">
                        {report.missingNationalityCount} checked-in/out stay(s) in this period have no nationality
                        recorded on the primary guest and are excluded from this report.
                    </CardContent>
                </Card>
            )}

            <Card>
                <CardHeader>
                    <CardTitle>Foreign guest stays</CardTitle>
                    <CardDescription>
                        {report.totalStays} stays · {report.totalNights} nights · {report.currency}{' '}
                        {report.totalTourismTax} tourism tax posted in range.
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <form onSubmit={apply} className="flex flex-wrap items-end gap-3">
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="nn-from">From</Label>
                            <Input
                                id="nn-from"
                                type="date"
                                value={from}
                                onChange={(e) => setFrom(e.target.value)}
                                className="tabular-nums"
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1">
                            <Label htmlFor="nn-to">To</Label>
                            <Input
                                id="nn-to"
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

                    {report.rows.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No non-national stays in this period.</p>
                    ) : (
                        <div
                            tabIndex={0}
                            role="region"
                            aria-label="Non-national guests table"
                            className="overflow-x-auto"
                        >
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Stay</TableHead>
                                        <TableHead>Guest</TableHead>
                                        <TableHead>Nationality</TableHead>
                                        <TableHead>Document</TableHead>
                                        <TableHead>Dates</TableHead>
                                        <TableHead className="text-right">Nights</TableHead>
                                        <TableHead className="text-right">Guests</TableHead>
                                        <TableHead className="text-right">Tourism tax ({report.currency})</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {report.rows.map((r) => (
                                        <TableRow key={r.stayId}>
                                            <TableCell>
                                                <div className="font-medium tabular-nums">{r.stayReference}</div>
                                                <div className="text-xs text-muted-foreground">{r.unitName}</div>
                                            </TableCell>
                                            <TableCell className="font-medium">{r.guestName}</TableCell>
                                            <TableCell>{r.nationality}</TableCell>
                                            <TableCell className="font-mono text-xs tabular-nums">
                                                {r.documentNumber || '—'}
                                            </TableCell>
                                            <TableCell className="tabular-nums text-xs">
                                                {r.arrivalDate} → {r.departureDate}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{r.nightsInRange}</TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {r.adults}A / {r.children}C
                                            </TableCell>
                                            <TableCell className="text-right font-medium tabular-nums">
                                                {r.tourismTax}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                    <TableRow className="bg-muted/40 font-medium">
                                        <TableCell colSpan={5}>Total ({report.totalStays} stays)</TableCell>
                                        <TableCell className="text-right tabular-nums">{report.totalNights}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {report.totalAdults}A / {report.totalChildren}C
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {report.totalTourismTax}
                                        </TableCell>
                                    </TableRow>
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
