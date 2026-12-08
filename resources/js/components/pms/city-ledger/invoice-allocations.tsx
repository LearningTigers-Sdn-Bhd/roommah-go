import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { BadgeData } from '@/types/pms';

export type Allocation = {
    id: number;
    ar_payment_id: number;
    receipt_number: string | null;
    display_number: string;
    received_on: string;
    amount: string;
    status_badge: BadgeData;
    reversed_at: string | null;
    reversal_reason: string | null;
};

export function InvoiceAllocations({
    allocations,
    paymentsUrl,
    currency,
    canReverse,
}: {
    allocations: Allocation[];
    paymentsUrl: string;
    currency: string;
    canReverse: boolean;
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Allocations</CardTitle>
            </CardHeader>
            {allocations.length === 0 ? (
                <CardContent className="text-sm text-muted-foreground">No payments allocated.</CardContent>
            ) : (
                <Table className="tabular-nums">
                    <TableHeader>
                        <TableRow>
                            <TableHead>Receipt</TableHead>
                            <TableHead>Received on</TableHead>
                            <TableHead className="text-right">Amount ({currency})</TableHead>
                            <TableHead>Status</TableHead>
                            {canReverse && <TableHead>Actions</TableHead>}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {allocations.map((allocation) => {
                            const paymentUrl = `${paymentsUrl}/${allocation.ar_payment_id}`;
                            return (
                                <TableRow key={allocation.id}>
                                    <TableCell className="font-mono">
                                        {allocation.receipt_number ? (
                                            <a href={`${paymentUrl}/receipt`} className="underline">
                                                {allocation.receipt_number}
                                            </a>
                                        ) : (
                                            allocation.display_number
                                        )}
                                    </TableCell>
                                    <TableCell>{allocation.received_on}</TableCell>
                                    <TableCell className="text-right">{allocation.amount}</TableCell>
                                    <TableCell>
                                        <StatusBadge badge={allocation.status_badge} />
                                        {allocation.reversal_reason && (
                                            <p className="mt-1 text-sm text-muted-foreground">
                                                {allocation.reversal_reason}
                                            </p>
                                        )}
                                    </TableCell>
                                    {canReverse && (
                                        <TableCell>
                                            {!allocation.reversed_at && (
                                                <ReverseAllocationDialog
                                                    url={`${paymentUrl}/allocations/${allocation.id}/reverse`}
                                                />
                                            )}
                                        </TableCell>
                                    )}
                                </TableRow>
                            );
                        })}
                    </TableBody>
                </Table>
            )}
        </Card>
    );
}

function ReverseAllocationDialog({ url }: { url: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="outline" />}>Reverse</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Reverse allocation</DialogTitle>
                    <DialogDescription>Return this amount to the payment’s unallocated balance.</DialogDescription>
                </DialogHeader>
                <Form action={url} method="post" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-2">
                                <Label htmlFor="ar-reversal-reason">Reason</Label>
                                <Input id="ar-reversal-reason" name="reason" maxLength={500} required />
                                {Object.values(errors).map((error) => (
                                    <p key={error} role="alert" className="text-sm text-destructive">
                                        {error}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" variant="destructive" loading={processing}>
                                    Reverse allocation
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
