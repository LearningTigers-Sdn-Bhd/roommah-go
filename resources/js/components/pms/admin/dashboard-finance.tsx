import { DashboardCardHeader } from '@/components/pms/admin/dashboard-card-header';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type DashboardFinanceData = {
    commissions: { month: string; service: string; currency: string; total: string }[];
    payouts: { currency: string; due_on: string; amount: string }[];
};

export function FinanceSummary({ commissions, payouts }: Partial<DashboardFinanceData>) {
    return (
        <Card className="min-w-0 rounded-xl">
            <DashboardCardHeader
                title="Finance"
                description="Commission revenue and the next payout"
                href="/admin/commissions"
            />
            <CardContent className="grid gap-4 px-4 pb-4 text-sm sm:px-5 sm:pb-5">
                <div className="grid gap-1 rounded-lg border bg-muted/30 p-3">
                    <h3 className="text-xs font-medium text-muted-foreground">Next payout</h3>
                    {!payouts && <p role="status">Loading payouts…</p>}
                    {payouts?.length === 0 && <p>No pending payout vouchers.</p>}
                    {payouts?.map((row) => (
                        <p key={row.currency} className="font-medium tabular-nums">
                            {row.currency} {row.amount} · due {row.due_on}
                        </p>
                    ))}
                </div>
                <div className="grid gap-1">
                    <h3 className="text-xs font-medium text-muted-foreground">Commission revenue, last six months</h3>
                    {!commissions && <p role="status">Loading revenue…</p>}
                    {commissions?.length === 0 && <p>No commission revenue yet.</p>}
                    {commissions && commissions.length > 0 && (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Month</TableHead>
                                    <TableHead>Service</TableHead>
                                    <TableHead>Amount</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {commissions.map((row) => (
                                    <TableRow key={`${row.month}-${row.service}-${row.currency}`}>
                                        <TableCell>{row.month}</TableCell>
                                        <TableCell>{row.service.replaceAll('_', ' ')}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {row.currency} {row.total}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </div>
            </CardContent>
        </Card>
    );
}
