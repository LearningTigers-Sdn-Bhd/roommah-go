import { Head, Link } from '@inertiajs/react';

import type { ForecastMonthItem } from '@/components/pms/statements/types';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';

type PortalStatementRow = {
    id: number;
    number: string;
    month: string;
    monthLabel: string;
    revision: number;
    revisionLabel: string;
    isRevised: boolean;
    totalRevenue: string;
    totalCosts: string;
    totalNet: string;
    ownerAmount: string;
    ownerAmountNegative: boolean;
    paidAmount: string;
    remainingAmount: string;
    issuedAt: string;
};

type Props = {
    page: {
        showAmounts: boolean;
        currency: string;
        statements: PortalStatementRow[];
        forecast: ForecastMonthItem[] | null;
    };
    baseUrl: string;
};

export default function OwnerStatements({ page, baseUrl }: Props) {
    return (
        <OwnerLayout title="Statements">
            <Head title="Owner statements" />

            <Card>
                <CardHeader>
                    <CardTitle>Issued statements</CardTitle>
                    <CardDescription>Monthly statements issued for your units.</CardDescription>
                </CardHeader>
                <CardContent>
                    {page.statements.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No statements have been issued yet.</p>
                    ) : (
                        <div
                            tabIndex={0}
                            role="region"
                            aria-label="Issued statements table"
                            className="overflow-x-auto"
                        >
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Month</TableHead>
                                        <TableHead className="text-right">Revenue ({page.currency})</TableHead>
                                        <TableHead className="text-right">Costs</TableHead>
                                        <TableHead className="text-right">Your amount</TableHead>
                                        <TableHead className="text-right">Paid</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {page.statements.map((st) => (
                                        <TableRow key={st.id}>
                                            <TableCell>
                                                <div className="flex items-center gap-2">
                                                    <span className="font-medium">{st.monthLabel}</span>
                                                    {st.isRevised && (
                                                        <Badge variant="outline">{st.revisionLabel}</Badge>
                                                    )}
                                                </div>
                                                <div className="text-xs text-muted-foreground tabular-nums">
                                                    {st.number}
                                                </div>
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{st.totalRevenue}</TableCell>
                                            <TableCell className="text-right tabular-nums">{st.totalCosts}</TableCell>
                                            <TableCell
                                                className={`text-right font-medium tabular-nums ${
                                                    st.ownerAmountNegative ? 'text-destructive-foreground' : ''
                                                }`}
                                            >
                                                {st.ownerAmount}
                                                {st.ownerAmountNegative && (
                                                    <span className="block text-xs font-normal">Owed by owner</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{st.paidAmount}</TableCell>
                                            <TableCell className="text-right">
                                                <Link
                                                    href={`${baseUrl}/statements/${st.id}`}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    View
                                                </Link>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>

            {page.showAmounts && page.forecast && page.forecast.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>12-month forecast</CardTitle>
                        <CardDescription>
                            Projected revenue from confirmed stays and scheduled recurring or one-off costs per month.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div
                            tabIndex={0}
                            role="region"
                            aria-label="12-month forecast table"
                            className="overflow-x-auto"
                        >
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Month</TableHead>
                                        <TableHead className="text-right">Booked nights</TableHead>
                                        <TableHead className="text-right">Revenue ({page.currency})</TableHead>
                                        <TableHead className="text-right">Costs</TableHead>
                                        <TableHead className="text-right">Projected owner net</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {page.forecast.map((f) => (
                                        <TableRow key={f.month}>
                                            <TableCell className="font-medium">{f.label}</TableCell>
                                            <TableCell className="text-right tabular-nums">{f.nights}</TableCell>
                                            <TableCell className="text-right tabular-nums">{f.revenue}</TableCell>
                                            <TableCell className="text-right tabular-nums">{f.costs}</TableCell>
                                            <TableCell
                                                className={`text-right font-medium tabular-nums ${
                                                    f.ownerAmount.startsWith('-') ? 'text-destructive-foreground' : ''
                                                }`}
                                            >
                                                {f.ownerAmount}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    </CardContent>
                </Card>
            )}
        </OwnerLayout>
    );
}
