import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { AgentPaymentReleaseDialog } from '@/components/pms/reports/agent-payment-release-dialog';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Row = {
    groupId: number;
    reference: string;
    company: string;
    arrival: string;
    stage: string;
    amount: string;
    due: string;
    status: BadgeData;
    canRelease: boolean;
};

type Props = {
    rows: Row[];
    total: string;
    baseUrl: string;
    currency: string;
    page: number;
    pages: number;
    canRelease: boolean;
    canViewBooking: boolean;
};

export default function AgentPayments({
    rows,
    total,
    baseUrl,
    currency,
    page,
    pages,
    canRelease,
    canViewBooking,
}: Props) {
    const [releasing, setReleasing] = useState<Row | null>(null);
    const url = `${baseUrl}/reports/agent-payments`;
    const outline = buttonVariants({ variant: 'outline' });

    return (
        <AppLayout
            title="Agent payments due"
            actions={
                <>
                    <Link href={`${baseUrl}/reports`} className={outline}>
                        All reports
                    </Link>
                    <a href={`${url}.csv`} className={outline}>
                        Download CSV
                    </a>
                    <a href={`${url}.pdf`} className={outline}>
                        Download PDF
                    </a>
                </>
            }
        >
            <Head title="Agent payments due" />
            <Card>
                <CardContent className="overflow-auto">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Booking reference</TableHead>
                                <TableHead>Agent</TableHead>
                                <TableHead>Arrival</TableHead>
                                <TableHead>Stage</TableHead>
                                <TableHead className="text-right">Amount due ({currency})</TableHead>
                                <TableHead>Due by</TableHead>
                                <TableHead>Status</TableHead>
                                {canRelease && (
                                    <TableHead>
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                )}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {rows.map((row) => (
                                <TableRow key={row.groupId}>
                                    <TableCell>
                                        {canViewBooking ? (
                                            <Link
                                                href={`${baseUrl}/stay-groups/${row.groupId}`}
                                                className="font-mono text-primary underline-offset-4 hover:underline"
                                            >
                                                {row.reference}
                                            </Link>
                                        ) : (
                                            row.reference
                                        )}
                                    </TableCell>
                                    <TableCell>{row.company}</TableCell>
                                    <TableCell className="tabular-nums">{row.arrival}</TableCell>
                                    <TableCell>{row.stage}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.amount}</TableCell>
                                    <TableCell className="tabular-nums">{row.due}</TableCell>
                                    <TableCell>
                                        <StatusBadge badge={row.status} />
                                    </TableCell>
                                    {canRelease && (
                                        <TableCell>
                                            {row.canRelease && (
                                                <Button size="sm" variant="outline" onClick={() => setReleasing(row)}>
                                                    Release units
                                                </Button>
                                            )}
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                            {rows.length === 0 && (
                                <TableRow>
                                    <TableCell colSpan={canRelease ? 8 : 7}>No agent payments due.</TableCell>
                                </TableRow>
                            )}
                        </TableBody>
                        <TableFooter>
                            <TableRow>
                                <TableCell colSpan={4}>Total</TableCell>
                                <TableCell className="text-right tabular-nums">{total}</TableCell>
                                <TableCell colSpan={canRelease ? 3 : 2} />
                            </TableRow>
                        </TableFooter>
                    </Table>
                </CardContent>
            </Card>
            {pages > 1 && (
                <nav aria-label="Report pages" className="flex items-center justify-end gap-2">
                    {page > 1 && (
                        <Link className={outline} href={`${url}?page=${page - 1}`}>
                            Previous
                        </Link>
                    )}
                    <span className="text-sm tabular-nums text-muted-foreground">
                        Page {page} of {pages}
                    </span>
                    {page < pages && (
                        <Link className={outline} href={`${url}?page=${page + 1}`}>
                            Next
                        </Link>
                    )}
                </nav>
            )}
            {releasing && (
                <AgentPaymentReleaseDialog
                    action={`${url}/${releasing.groupId}/releases`}
                    reference={releasing.reference}
                    stage={releasing.stage}
                    close={() => setReleasing(null)}
                />
            )}
        </AppLayout>
    );
}
