import { usePage } from '@inertiajs/react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { AuthShared } from '@/types/pms';

type BillPart = {
    lines: { label: string; quantity: number; amount: string }[];
    total: string;
};

export type AgentBill = { agent: BillPart; guest: BillPart };

export function AgentBillCard({ bill }: { bill?: AgentBill | null }) {
    const { props } = usePage<{ auth?: AuthShared }>();
    if (!bill) return null;
    const currency = props.auth?.property?.currency ?? 'MYR';

    return (
        <Card>
            <CardHeader>
                <CardTitle>Booking charges</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-6 lg:grid-cols-2">
                <BillTable title="Agent pays" part={bill.agent} currency={currency} />
                <BillTable title="Guest pays at the property" part={bill.guest} currency={currency} />
            </CardContent>
        </Card>
    );
}

function BillTable({ title, part, currency }: { title: string; part: BillPart; currency: string }) {
    return (
        <section className="grid content-start gap-2">
            <h3 className="text-sm font-medium">{title}</h3>
            <Table aria-label={title}>
                <TableHeader>
                    <TableRow>
                        <TableHead>Item</TableHead>
                        <TableHead className="text-right">Qty</TableHead>
                        <TableHead className="text-right">Amount ({currency})</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {part.lines.map((line) => (
                        <TableRow key={line.label}>
                            <TableCell>{line.label}</TableCell>
                            <TableCell className="text-right tabular-nums">{line.quantity}</TableCell>
                            <TableCell className="text-right tabular-nums">{line.amount}</TableCell>
                        </TableRow>
                    ))}
                    {part.lines.length === 0 && (
                        <TableRow>
                            <TableCell colSpan={3} className="text-muted-foreground">
                                No charges
                            </TableCell>
                        </TableRow>
                    )}
                </TableBody>
                <TableFooter>
                    <TableRow>
                        <TableCell colSpan={2}>Total</TableCell>
                        <TableCell className="text-right tabular-nums">{part.total}</TableCell>
                    </TableRow>
                </TableFooter>
            </Table>
        </section>
    );
}
