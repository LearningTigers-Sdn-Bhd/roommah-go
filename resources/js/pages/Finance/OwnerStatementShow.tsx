import { Form, Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState } from 'react';

import { RecordPayoutDialog } from '@/components/pms/statements/record-payout-dialog';
import type { StaffOwnerStatementDetailData } from '@/components/pms/statements/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    detail: StaffOwnerStatementDetailData;
    methodOptions: EnumOption[];
    canManage: boolean;
    baseUrl: string;
    statementBase: string;
};

export default function OwnerStatementShow({ detail, methodOptions, canManage, baseUrl, statementBase }: Props) {
    const [payoutOpen, setPayoutOpen] = useState(false);
    const snap = detail.currentSnapshot ?? detail.live;

    return (
        <AppLayout
            title={`${detail.ownerName} · ${detail.monthLabel}`}
            actions={
                <div className="flex items-center gap-2">
                    <Link
                        href={`${baseUrl}?month=${detail.month}`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        <ArrowLeft className="size-3.5" aria-hidden="true" />
                        Back
                    </Link>
                    {detail.currentSnapshot && (
                        <a href="?format=pdf" className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            Download PDF
                        </a>
                    )}
                    {canManage && detail.canIssueMonth && (!detail.current || detail.outOfDate) && (
                        <Form action={`${baseUrl}/${detail.ownerId}/${detail.month}`} method="post">
                            {({ processing }) => (
                                <>
                                    <input
                                        type="hidden"
                                        name="expected_revision"
                                        value={detail.current ? detail.current.revision : 0}
                                    />
                                    <Button type="submit" size="sm" loading={processing}>
                                        {detail.current ? 'Reissue statement' : 'Issue statement'}
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                    {canManage && detail.current && detail.canRecordPayout && (
                        <Button size="sm" variant="outline" onClick={() => setPayoutOpen(true)}>
                            Record payout
                        </Button>
                    )}
                </div>
            }
        >
            <Head title={`Statement · ${detail.ownerName} · ${detail.monthLabel}`} />

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Revenue ({detail.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{snap.totalRevenue}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Costs ({detail.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{snap.totalCosts}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>
                            {detail.ownerAmountNegative ? 'Owed by owner' : 'Owner payout'} ({detail.currency})
                        </CardDescription>
                        <CardTitle
                            className={`tabular-nums ${detail.ownerAmountNegative ? 'text-destructive-foreground' : ''}`}
                        >
                            {snap.ownerAmount}
                        </CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Paid / Remaining ({detail.currency})</CardDescription>
                        <CardTitle className="tabular-nums">
                            {detail.paidAmount} / {detail.remainingAmount}
                        </CardTitle>
                    </CardHeader>
                </Card>
            </div>

            {detail.outOfDate && (
                <Card className="border-warning/40 bg-warning/5">
                    <CardContent className="py-3 text-sm">
                        Ledger charges or property costs changed since {detail.current?.number} (
                        {detail.current?.revisionLabel}). Live owner amount is{' '}
                        <span className="font-medium tabular-nums">
                            {detail.currency} {detail.live.ownerAmount}
                        </span>
                        . Reissue to freeze a new revision.
                    </CardContent>
                </Card>
            )}

            <Card>
                <CardHeader>
                    <div className="flex flex-wrap items-center gap-2">
                        <CardTitle>Unit breakdown</CardTitle>
                        {detail.current ? (
                            <>
                                <Badge variant="outline">{detail.current.number}</Badge>
                                <Badge variant="outline">{detail.current.revisionLabel}</Badge>
                                <StatusBadge badge={detail.current.statusBadge} />
                            </>
                        ) : (
                            <Badge variant="outline">Draft preview</Badge>
                        )}
                    </div>
                    <CardDescription>
                        Ledger receipts: {detail.currency} {snap.ledgerPaymentsTotal} · Refunds: {detail.currency}{' '}
                        {snap.ledgerRefundsTotal}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <div tabIndex={0} role="region" aria-label="Unit breakdown table" className="overflow-x-auto">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Unit</TableHead>
                                    <TableHead className="text-right">Nights</TableHead>
                                    <TableHead className="text-right">Share</TableHead>
                                    <TableHead className="text-right">Revenue</TableHead>
                                    <TableHead className="text-right">Costs</TableHead>
                                    <TableHead className="text-right">Net</TableHead>
                                    <TableHead className="text-right">Fee</TableHead>
                                    <TableHead className="text-right">Owner</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {snap.lines.map((line) => (
                                    <TableRow key={`${line.periodId}-${line.ownedFrom}`}>
                                        <TableCell>
                                            <div className="font-medium">
                                                {line.unitName}
                                                {line.freeStayKind &&
                                                    (line.freeStayKind === 'owner_use'
                                                        ? ' · Owner use'
                                                        : ' · Complimentary')}
                                            </div>
                                            <div className="text-xs text-muted-foreground tabular-nums">
                                                {line.ownedFrom} → {line.ownedTo}
                                            </div>
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{line.nights}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {line.ownershipSharePercent}%
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{line.revenue}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {line.costsTotal}
                                            {line.freeStayKind &&
                                                line.costs.map((cost, i) => (
                                                    <div key={i} className="text-xs text-muted-foreground">
                                                        {cost.name} {cost.amount}
                                                    </div>
                                                ))}
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{line.net}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {line.managementFeeAmount} ({line.managementFeePercent}%)
                                        </TableCell>
                                        <TableCell className="text-right font-medium tabular-nums">
                                            {line.ownerAmount}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                </CardContent>
            </Card>

            <div className="grid gap-4 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Payouts</CardTitle>
                        <CardDescription>Immutable payouts recorded for {detail.monthLabel}.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        {detail.payouts.length === 0 ? (
                            <p className="text-sm text-muted-foreground">No payouts recorded yet.</p>
                        ) : (
                            <div className="flex flex-col gap-2">
                                {detail.payouts.map((p) => (
                                    <div
                                        key={p.id}
                                        className="flex items-center justify-between rounded-lg border px-3 py-2 text-sm"
                                    >
                                        <div>
                                            <div className="font-medium tabular-nums">{p.number}</div>
                                            <div className="text-xs text-muted-foreground">
                                                {p.paidOn} · {p.methodLabel}
                                                {p.reference ? ` · ${p.reference}` : ''}
                                            </div>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <div className="font-medium tabular-nums">
                                                {detail.currency} {p.amount}
                                            </div>
                                            <a
                                                href={`?format=pdf&payout=${p.id}`}
                                                className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                            >
                                                Voucher
                                            </a>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Revisions</CardTitle>
                        <CardDescription>Every issued revision is kept permanently.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        {detail.revisions.length === 0 ? (
                            <p className="text-sm text-muted-foreground">Not issued yet.</p>
                        ) : (
                            <div className="flex flex-col gap-2">
                                {detail.revisions.map((rev) => (
                                    <div
                                        key={rev.id}
                                        className="flex items-center justify-between rounded-lg border px-3 py-2 text-sm"
                                    >
                                        <div className="flex flex-col gap-0.5">
                                            <div className="flex items-center gap-2">
                                                <span className="font-medium tabular-nums">{rev.number}</span>
                                                <Badge variant="outline">{rev.revisionLabel}</Badge>
                                                <StatusBadge badge={rev.statusBadge} />
                                            </div>
                                            <span className="text-xs text-muted-foreground tabular-nums">
                                                Owner amount: {detail.currency} {rev.ownerAmount}
                                            </span>
                                        </div>
                                        {canManage && rev.status !== 'archived' && (
                                            <Form action={`${statementBase}/${rev.id}/archive`} method="post">
                                                {({ processing }) => (
                                                    <Button
                                                        type="submit"
                                                        size="sm"
                                                        variant="ghost"
                                                        loading={processing}
                                                    >
                                                        Archive
                                                    </Button>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </CardContent>
                </Card>
            </div>

            {payoutOpen && detail.current && (
                <RecordPayoutDialog
                    open={payoutOpen}
                    onOpenChange={setPayoutOpen}
                    actionUrl={`${statementBase}/${detail.current.id}/payouts`}
                    currency={detail.currency}
                    remainingAmount={detail.remainingAmount}
                    today={detail.today}
                    methodOptions={methodOptions}
                />
            )}
        </AppLayout>
    );
}
