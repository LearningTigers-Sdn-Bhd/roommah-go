import { Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Card, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { BadgeData } from '@/types/pms';

type CreditNote = {
    id: number;
    number: string;
    issued_on: string;
    reason: string | null;
    amount: string;
    status_badge: BadgeData;
};

export function InvoiceCreditNotes({
    notes,
    currency,
    indexUrl,
}: {
    notes: CreditNote[];
    currency: string;
    indexUrl: string;
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Credit notes</CardTitle>
            </CardHeader>
            <Table className="tabular-nums">
                <TableHeader>
                    <TableRow>
                        <TableHead>Number</TableHead>
                        <TableHead>Issued</TableHead>
                        <TableHead>Reason</TableHead>
                        <TableHead className="text-right">Amount ({currency})</TableHead>
                        <TableHead>Status</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {notes.map((note) => (
                        <TableRow key={note.id}>
                            <TableCell>
                                <Link href={`${indexUrl}/${note.id}`} className="underline">
                                    {note.number}
                                </Link>
                            </TableCell>
                            <TableCell>{note.issued_on}</TableCell>
                            <TableCell>{note.reason}</TableCell>
                            <TableCell className="text-right">{note.amount}</TableCell>
                            <TableCell>
                                <StatusBadge badge={note.status_badge} />
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </Card>
    );
}
