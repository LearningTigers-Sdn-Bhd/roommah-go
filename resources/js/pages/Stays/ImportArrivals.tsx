import { Head, Link, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type ImportRow = {
    number: number;
    reference: string;
    guest: string;
    unit: string;
    unit_type: string;
    arrival: string;
    departure: string;
    adults: number;
    children: number;
    total: string;
    deposit: string;
    outcome: string;
    problems: string[];
};

type Plan = { rows: ImportRow[]; go_live: string; migration_until: string; business_date: string };
type Props = { url: string; dates: Plan };

export default function ImportArrivals({ url, dates }: Props) {
    const form = useForm<{ file: File | null; reason: string }>({
        file: null,
        reason: 'Imported from old system arrival list',
    });
    const [plan, setPlan] = useState<Plan | null>(null);
    const [problem, setProblem] = useState('');
    const [loading, setLoading] = useState(false);
    const request = useRef<AbortController | null>(null);
    const newRows = plan?.rows.filter((row) => !['already_imported', 'skipped'].includes(row.outcome)) ?? [];
    const canImport = newRows.length > 0 && newRows.every((row) => row.problems.length === 0);

    async function preview(file: File) {
        request.current?.abort();
        const controller = new AbortController();
        request.current = controller;
        form.setData('file', file);
        form.clearErrors();
        setPlan(null);
        setProblem('');
        setLoading(true);
        try {
            if (!/\.(csv|xlsx)$/i.test(file.name) || file.size > 2 * 1024 * 1024) {
                throw new Error('Choose a CSV or XLSX file up to 2 MB.');
            }
            const body = new FormData();
            body.set('file', file);
            const xsrf = document.cookie.split('; ').find((cookie) => cookie.startsWith('XSRF-TOKEN='));
            const response = await fetch(`${url}/preview`, {
                method: 'POST',
                body,
                signal: controller.signal,
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(xsrf?.slice(11) ?? '') },
            });
            if (!response.ok) {
                const error: { errors?: { file?: string[] } } = await response.json().catch(() => ({}));
                throw new Error(error.errors?.file?.[0] ?? 'The arrival file could not be previewed.');
            }
            const result: Plan = await response.json();
            setPlan(result);
        } catch (error) {
            if (!controller.signal.aborted) setProblem(error instanceof Error ? error.message : 'Preview failed.');
        } finally {
            if (!controller.signal.aborted) setLoading(false);
        }
    }

    const staysUrl = url.slice(0, -'/import'.length);
    return (
        <AppLayout
            title="Import arrivals"
            actions={
                <Link href={staysUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to stays
                </Link>
            }
        >
            <Head title="Import arrivals" />
            <Card>
                <CardHeader>
                    <CardTitle>Arrival file</CardTitle>
                    <p className="text-sm text-muted-foreground">
                        Business date {dates.business_date} · Go-live {dates.go_live} · Deposit import closes{' '}
                        {dates.migration_until}
                    </p>
                </CardHeader>
                <CardContent className="grid gap-4">
                    <div className="flex gap-2">
                        <a href={`${url}/template/csv`} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            CSV template
                        </a>
                        <a href={`${url}/template/xlsx`} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            XLSX template
                        </a>
                    </div>
                    <form
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post(url, { forceFormData: true });
                        }}
                    >
                        <div
                            className="grid gap-2 rounded-md border border-dashed p-4"
                            onDragOver={(event) => event.preventDefault()}
                            onDrop={(event) => {
                                event.preventDefault();
                                const file = event.dataTransfer.files[0];
                                if (file) void preview(file);
                            }}
                        >
                            <label className="grid gap-2 text-sm">
                                Upload eZee CSV or completed template
                                <Input
                                    type="file"
                                    accept=".csv,.xlsx"
                                    onChange={(event) => {
                                        const file = event.target.files?.[0];
                                        if (file) void preview(file);
                                    }}
                                />
                            </label>
                            {form.data.file && <p className="text-sm text-muted-foreground">{form.data.file.name}</p>}
                        </div>
                        {loading && (
                            <p role="status" className="text-sm">
                                Reading the arrival file…
                            </p>
                        )}
                        {(problem || form.errors.file) && (
                            <p role="alert" className="text-sm text-destructive-foreground">
                                {problem || form.errors.file}
                            </p>
                        )}
                        {plan && <ArrivalRows rows={plan.rows} />}
                        <label className="grid max-w-xl gap-2 text-sm">
                            Reason
                            <Input
                                required
                                maxLength={500}
                                value={form.data.reason}
                                onChange={(event) => form.setData('reason', event.target.value)}
                            />
                        </label>
                        {form.errors.reason && (
                            <p role="alert" className="text-sm text-destructive-foreground">
                                {form.errors.reason}
                            </p>
                        )}
                        <Button className="w-fit" loading={form.processing} disabled={!canImport || loading}>
                            Import {newRows.length > 0 ? `${newRows.length} units` : 'arrivals'}
                        </Button>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}

function ArrivalRows({ rows }: { rows: ImportRow[] }) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    <TableHead>Reference</TableHead>
                    <TableHead>Guest</TableHead>
                    <TableHead>Unit</TableHead>
                    <TableHead>Stay</TableHead>
                    <TableHead>Guests</TableHead>
                    <TableHead>Total</TableHead>
                    <TableHead>Deposit</TableHead>
                    <TableHead>Result</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {rows.map((row) => (
                    <TableRow key={row.number}>
                        <TableCell>{row.reference}</TableCell>
                        <TableCell>{row.guest}</TableCell>
                        <TableCell>{row.unit || row.unit_type}</TableCell>
                        <TableCell>
                            {row.arrival} – {row.departure}
                        </TableCell>
                        <TableCell>
                            {row.adults} / {row.children}
                        </TableCell>
                        <TableCell>{row.total}</TableCell>
                        <TableCell>{row.deposit}</TableCell>
                        <TableCell>
                            {row.problems.length > 0 ? (
                                <span className="text-destructive-foreground">{row.problems.join(' ')}</span>
                            ) : (
                                <span className="capitalize">{row.outcome.replaceAll('_', ' ')}</span>
                            )}
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}
