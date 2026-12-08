import { Form, Head, Link } from '@inertiajs/react';
import { AlertTriangle, CheckCircle2, ShieldAlert } from 'lucide-react';
import { useState } from 'react';

import { FixPackagePrice } from '@/components/pms/night-audit/fix-package-price';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type ReadinessItem = {
    check: string;
    label: string;
    blocker: boolean;
    stayId: number | null;
    stayRef: string;
    guestName: string;
    detail: string;
    advice: string;
    stayUrl: string;
    folioUrl: string;
};

type ReadinessReport = {
    businessDate: string;
    status: string;
    dateEnded: boolean;
    blockerCount: number;
    warningCount: number;
    blockers: ReadinessItem[];
    warnings: ReadinessItem[];
};

type AuditStepRow = {
    step: string;
    status: string;
    processedCount: number;
    failedCount: number;
};

type AuditExceptionRow = {
    id: number;
    step: string;
    stayId: number | null;
    type: string;
    message: string;
    fixPriceUrl?: string;
    fixPricePreviewUrl?: string;
};

type AuditHistoryRow = {
    id: number;
    date: string;
    trigger: string;
    status: string;
    forced: boolean;
    forceReason: string;
    exceptionCount: number;
    steps: AuditStepRow[];
    exceptions: AuditExceptionRow[];
};

type Props = {
    businessDate: string;
    currency: string;
    canForce: boolean;
    readiness: ReadinessReport;
    audits: AuditHistoryRow[];
    urls: { run: string };
};

export default function NightAuditIndex({ businessDate, currency, canForce, readiness, audits, urls }: Props) {
    const [forced, setForced] = useState(false);

    return (
        <AppLayout title="Night Audit">
            <Head title="Night Audit" />
            <div className="flex flex-col gap-6">
                <div className="flex flex-col gap-1">
                    <h1 className="text-2xl font-semibold tracking-tight">Night audit</h1>
                    <p className="text-sm text-muted-foreground tabular-nums">
                        Current business date: <span className="font-medium text-foreground">{businessDate}</span> ·{' '}
                        {readiness.dateEnded ? 'Date ended (ready to close)' : 'Business date has not ended yet'}
                    </p>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2 text-base">
                            {readiness.blockerCount > 0 ? (
                                <ShieldAlert className="size-4 text-destructive" />
                            ) : (
                                <CheckCircle2 className="size-4 text-success" />
                            )}
                            Readiness checks ({readiness.blockerCount} blockers, {readiness.warningCount} warnings)
                        </CardTitle>
                        <CardDescription>
                            Open blockers stop a normal run. Warnings are handled automatically by property policy.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {readiness.blockers.length > 0 && (
                            <ReadinessList title="Fix before running (blockers)" items={readiness.blockers} />
                        )}
                        {readiness.warnings.length > 0 && (
                            <ReadinessList title="Needs a look (warnings)" items={readiness.warnings} />
                        )}
                        {readiness.blockers.length === 0 && readiness.warnings.length === 0 && (
                            <p className="text-sm text-muted-foreground">Everything is ready for {businessDate}.</p>
                        )}
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">Run night audit</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Form action={urls.run} method="post" className="flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    {errors.night_audit && (
                                        <p role="alert" className="text-sm text-destructive-foreground">
                                            {errors.night_audit}
                                        </p>
                                    )}
                                    {canForce && (
                                        <div className="flex flex-col gap-2">
                                            <label className="flex items-center gap-2 text-sm">
                                                <input
                                                    type="checkbox"
                                                    name="forced"
                                                    value="true"
                                                    checked={forced}
                                                    onChange={(e) => setForced(e.target.checked)}
                                                />
                                                Force close (skips readiness blockers, never skips an unfinished date)
                                            </label>
                                            {forced && (
                                                <div className="flex flex-col gap-1.5">
                                                    <Label htmlFor="force_reason">Force reason</Label>
                                                    <Input id="force_reason" name="force_reason" required />
                                                    {errors.force_reason && (
                                                        <p className="text-sm text-destructive-foreground">
                                                            {errors.force_reason}
                                                        </p>
                                                    )}
                                                </div>
                                            )}
                                        </div>
                                    )}
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            {forced ? 'Force night audit' : `Run night audit for ${businessDate}`}
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">Recent audit runs</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Business date</TableHead>
                                    <TableHead>Trigger</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>Steps</TableHead>
                                    <TableHead>Exceptions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {audits.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell className="align-top tabular-nums">
                                            <div>{row.date}</div>
                                            {row.forced && (
                                                <div className="text-xs text-muted-foreground">
                                                    Forced: {row.forceReason}
                                                </div>
                                            )}
                                        </TableCell>
                                        <TableCell className="align-top">{row.trigger}</TableCell>
                                        <TableCell className="align-top">
                                            <Badge variant={row.status === 'completed' ? 'secondary' : 'destructive'}>
                                                {row.status}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="align-top">
                                            <div className="flex flex-col gap-1 text-xs tabular-nums">
                                                {row.steps.map((s) => (
                                                    <div key={s.step}>
                                                        {s.step}: {s.status} ({s.processedCount} ok
                                                        {s.failedCount > 0 ? `, ${s.failedCount} failed` : ''})
                                                    </div>
                                                ))}
                                            </div>
                                        </TableCell>
                                        <TableCell className="align-top">
                                            {row.exceptions.length === 0 ? (
                                                <span className="text-xs text-muted-foreground">None</span>
                                            ) : (
                                                <div className="flex flex-col gap-1 text-xs">
                                                    {row.exceptions.map((ex) => (
                                                        <div key={ex.id} className="text-destructive-foreground">
                                                            <p>
                                                                {ex.type}: {ex.message}
                                                            </p>
                                                            {ex.fixPriceUrl && ex.fixPricePreviewUrl && (
                                                                <FixPackagePrice
                                                                    url={ex.fixPriceUrl}
                                                                    previewUrl={ex.fixPricePreviewUrl}
                                                                    currency={currency}
                                                                />
                                                            )}
                                                        </div>
                                                    ))}
                                                </div>
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                                {audits.length === 0 && (
                                    <TableRow>
                                        <TableCell
                                            colSpan={5}
                                            className="py-6 text-center text-sm text-muted-foreground"
                                        >
                                            No night audit runs yet.
                                        </TableCell>
                                    </TableRow>
                                )}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}

function ReadinessList({ title, items }: { title: string; items: ReadinessItem[] }) {
    return (
        <div className="flex flex-col gap-2">
            <h2 className="flex items-center gap-1.5 text-sm font-medium">
                <AlertTriangle className="size-4 text-warning" />
                {title}
            </h2>
            <div className="flex flex-col gap-2">
                {items.map((item, idx) => (
                    <div
                        key={`${item.check}-${item.stayId ?? idx}`}
                        className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
                    >
                        <div className="flex flex-col gap-0.5">
                            <div className="font-medium">
                                {item.label} · {item.stayRef} ({item.guestName})
                            </div>
                            <div className="text-xs text-muted-foreground">
                                {item.detail} {item.advice}
                            </div>
                        </div>
                        <div className="flex items-center gap-2">
                            <Link href={item.folioUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                Open folio
                            </Link>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}
