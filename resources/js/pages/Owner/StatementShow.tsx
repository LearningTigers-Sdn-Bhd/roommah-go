import { Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import type { OwnerPayoutItem, StatementCostItem } from '@/components/pms/statements/types';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';

type PortalLine = {
    freeStayKind?: 'owner_use' | 'complimentary';
    unitName: string;
    unitTypeName: string;
    ownedFrom: string;
    ownedTo: string;
    nights: number;
    revenue: string;
    costs: StatementCostItem[];
    costsTotal: string;
    net: string;
    ownershipSharePercent: string;
    ownerAmount: string;
};

type Props = {
    statement: {
        id: number;
        number: string;
        month: string;
        monthLabel: string;
        revision: number;
        revisionLabel: string;
        isRevised: boolean;
        currency: string;
        propertyName: string;
        ownerName: string;
        totalRevenue: string;
        totalCosts: string;
        totalNet: string;
        ownerAmount: string;
        ownerAmountNegative: boolean;
        paidAmount: string;
        remainingAmount: string;
        issuedAt: string;
        lines: PortalLine[];
        payouts: OwnerPayoutItem[];
    };
    baseUrl: string;
};

export default function OwnerStatementShow({ statement, baseUrl }: Props) {
    return (
        <OwnerLayout
            title={`${statement.monthLabel} statement`}
            actions={
                <>
                    <a href="?format=pdf" className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Download PDF
                    </a>
                    <Link href={`${baseUrl}/statements`} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        <ArrowLeft className="size-3.5" aria-hidden="true" />
                        Back to statements
                    </Link>
                </>
            }
        >
            <Head title={`Statement ${statement.number}`} />

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Revenue ({statement.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{statement.totalRevenue}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Costs ({statement.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{statement.totalCosts}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>
                            {statement.ownerAmountNegative ? 'Owed by owner' : 'Your payout'} ({statement.currency})
                        </CardDescription>
                        <CardTitle
                            className={`tabular-nums ${
                                statement.ownerAmountNegative ? 'text-destructive-foreground' : ''
                            }`}
                        >
                            {statement.ownerAmount}
                        </CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Paid / Remaining ({statement.currency})</CardDescription>
                        <CardTitle className="tabular-nums">
                            {statement.paidAmount} / {statement.remainingAmount}
                        </CardTitle>
                    </CardHeader>
                </Card>
            </div>

            <Card>
                <CardHeader>
                    <div className="flex flex-wrap items-center gap-2">
                        <CardTitle>{statement.number}</CardTitle>
                        <Badge variant="outline">{statement.revisionLabel}</Badge>
                    </div>
                    <CardDescription>Issued on {statement.issuedAt}</CardDescription>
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
                                    <TableHead className="text-right">Your amount</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {statement.lines.map((line) => (
                                    <TableRow key={`${line.unitName}-${line.ownedFrom}`}>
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
                                        <TableCell
                                            className={`text-right font-medium tabular-nums ${
                                                line.ownerAmount.startsWith('-') ? 'text-destructive-foreground' : ''
                                            }`}
                                        >
                                            {line.ownerAmount}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                </CardContent>
            </Card>

            {statement.payouts.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Payouts received</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {statement.payouts.map((p) => (
                            <Link
                                key={p.id}
                                href={`${baseUrl}/payouts/${p.id}`}
                                className="flex items-center justify-between rounded-lg border px-3 py-2 text-sm hover:bg-muted/40"
                            >
                                <div>
                                    <div className="font-medium tabular-nums">{p.number}</div>
                                    <div className="text-xs text-muted-foreground">
                                        {p.paidOn} · {p.methodLabel}
                                    </div>
                                </div>
                                <div className="font-medium tabular-nums">
                                    {statement.currency} {p.amount}
                                </div>
                            </Link>
                        ))}
                    </CardContent>
                </Card>
            )}
        </OwnerLayout>
    );
}
