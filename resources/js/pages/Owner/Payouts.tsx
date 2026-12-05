import { Head, Link } from '@inertiajs/react';

import type { OwnerPayoutItem } from '@/components/pms/statements/types';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';

type Props = {
    payouts: OwnerPayoutItem[];
    currency: string;
    baseUrl: string;
};

export default function OwnerPayouts({ payouts, currency, baseUrl }: Props) {
    return (
        <OwnerLayout title="Payouts">
            <Head title="Owner payouts" />

            <Card>
                <CardHeader>
                    <CardTitle>Payout history</CardTitle>
                    <CardDescription>Recorded transfers against your issued monthly statements.</CardDescription>
                </CardHeader>
                <CardContent>
                    {payouts.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">No payouts have been recorded yet.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Payout history table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Voucher</TableHead>
                                        <TableHead>Statement month</TableHead>
                                        <TableHead>Paid on</TableHead>
                                        <TableHead>Method</TableHead>
                                        <TableHead className="text-right">Amount ({currency})</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {payouts.map((p) => (
                                        <TableRow key={p.id}>
                                            <TableCell className="font-medium tabular-nums">{p.number}</TableCell>
                                            <TableCell>{p.monthLabel}</TableCell>
                                            <TableCell className="tabular-nums">{p.paidOn}</TableCell>
                                            <TableCell>{p.methodLabel}</TableCell>
                                            <TableCell className="text-right font-medium tabular-nums">
                                                {p.amount}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <Link
                                                    href={`${baseUrl}/payouts/${p.id}`}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    Receipt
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
        </OwnerLayout>
    );
}
