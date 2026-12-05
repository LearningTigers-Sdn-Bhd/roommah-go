import { Form, Head, Link, router } from '@inertiajs/react';

import type { StaffOwnerStatementsPageData } from '@/components/pms/statements/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    page: StaffOwnerStatementsPageData;
    canManage: boolean;
    baseUrl: string;
};

export default function OwnerStatements({ page, canManage, baseUrl }: Props) {
    const changeMonth = (next: string) => {
        if (!next) return;
        router.get(baseUrl, { month: next }, { preserveState: true, preserveScroll: true });
    };

    return (
        <AppLayout
            title="Owner statements"
            actions={
                <div className="flex items-center gap-2">
                    <div className="flex items-center gap-2">
                        <Label htmlFor="statements-month" className="text-xs text-muted-foreground">
                            Month
                        </Label>
                        <Input
                            id="statements-month"
                            type="month"
                            value={page.month}
                            onChange={(e) => changeMonth(e.target.value)}
                            className="w-40 tabular-nums"
                        />
                    </div>
                    {canManage && page.canIssueMonth && page.pendingIssueCount > 0 && (
                        <Form action={`${baseUrl}/issue-all`} method="post">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="month" value={page.month} />
                                    <Button type="submit" size="sm" loading={processing}>
                                        Issue all ({page.pendingIssueCount})
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </div>
            }
        >
            <Head title={`Owner statements · ${page.monthLabel}`} />

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Revenue ({page.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{page.totalRevenue}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Costs ({page.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{page.totalCosts}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Owners net ({page.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{page.totalOwnerAmount}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-2">
                        <CardDescription>Paid out ({page.currency})</CardDescription>
                        <CardTitle className="tabular-nums">{page.totalPaid}</CardTitle>
                    </CardHeader>
                </Card>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>{page.monthLabel}</CardTitle>
                    <CardDescription>
                        {page.canIssueMonth
                            ? 'Calculated strictly from posted folio lines and property costs.'
                            : 'This month is still in progress. Statements can be issued once the calendar month ends.'}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {page.rows.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No unit owners held units in this month.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Owner statements table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Owner</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Revenue</TableHead>
                                        <TableHead className="text-right">Costs</TableHead>
                                        <TableHead className="text-right">Management fee</TableHead>
                                        <TableHead className="text-right">Owner amount</TableHead>
                                        <TableHead className="text-right">Paid</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {page.rows.map((row) => (
                                        <TableRow key={row.ownerId}>
                                            <TableCell>
                                                <div className="font-medium">{row.ownerName}</div>
                                                {row.number && (
                                                    <div className="flex items-center gap-1.5 text-xs text-muted-foreground tabular-nums">
                                                        <span>{row.number}</span>
                                                        <Badge variant="outline">{row.revisionLabel}</Badge>
                                                    </div>
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                <StatusBadge badge={row.statusBadge} />
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {row.totalRevenue}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{row.totalCosts}</TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {row.managementFeeAmount}
                                            </TableCell>
                                            <TableCell
                                                className={`text-right font-medium tabular-nums ${
                                                    row.ownerAmountNegative ? 'text-destructive-foreground' : ''
                                                }`}
                                            >
                                                {row.ownerAmount}
                                                {row.ownerAmountNegative && (
                                                    <span className="block text-xs font-normal">Owed by owner</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{row.paidAmount}</TableCell>
                                            <TableCell className="text-right">
                                                <Link
                                                    href={`${baseUrl}/${row.ownerId}/${page.month}`}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    Open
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
        </AppLayout>
    );
}
