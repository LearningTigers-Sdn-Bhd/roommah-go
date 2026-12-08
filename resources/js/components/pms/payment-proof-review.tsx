import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Input } from '@/components/ui/input';

export type ReviewProof = {
    id: number;
    amount: string;
    reference: string | null;
    file_name: string;
    status: string;
    status_label: string;
    reject_reason: string | null;
};
export type ReviewMethod = { id: number; name: string };

export function PaymentProofReview({
    title,
    base,
    proofs,
    methods,
    currency,
    canReview,
}: {
    title: string;
    base: string;
    proofs?: ReviewProof[] | null;
    methods?: ReviewMethod[] | null;
    currency: string;
    canReview: boolean;
}) {
    if (!proofs?.length) return null;
    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
            </CardHeader>
            <CardContent>
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Proof</TableHead>
                            <TableHead>Reference</TableHead>
                            <TableHead>Amount ({currency})</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead>Review</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {proofs.map((proof) => (
                            <TableRow key={proof.id}>
                                <TableCell>
                                    <a className="text-primary hover:underline" href={`${base}/${proof.id}/file`}>
                                        {proof.file_name}
                                    </a>
                                </TableCell>
                                <TableCell>{proof.reference ?? '—'}</TableCell>
                                <TableCell className="tabular-nums">{proof.amount}</TableCell>
                                <TableCell>{proof.status_label}</TableCell>
                                <TableCell>
                                    {canReview && proof.status === 'submitted' ? (
                                        <div className="flex flex-wrap gap-2">
                                            {!!methods?.length && (
                                                <Review action={`${base}/${proof.id}/accept`} methods={methods} />
                                            )}
                                            <Review action={`${base}/${proof.id}/reject`} />
                                        </div>
                                    ) : (
                                        (proof.reject_reason ?? '—')
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </CardContent>
        </Card>
    );
}

function Review({ action, methods }: { action: string; methods?: ReviewMethod[] }) {
    const [open, setOpen] = useState(false);
    const accept = !!methods;
    const title = accept ? 'Accept proof' : 'Reject proof';
    const choices = methods?.map((method) => ({ value: method.id, label: method.name })) ?? [];
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant={accept ? 'outline' : 'destructive-outline'} size="sm" />}>
                {title}
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                </DialogHeader>
                <Form action={action} method="post" onSuccess={() => setOpen(false)} className="flex flex-col gap-3">
                    {({ errors, processing }) => (
                        <>
                            {accept ? (
                                <div className="flex flex-col gap-1 text-sm">
                                    <span>Payment method</span>
                                    <Select
                                        name="payment_method_id"
                                        items={choices}
                                        defaultValue={choices[0]?.value}
                                        required
                                    >
                                        <SelectTrigger aria-label="Payment method">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {choices.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                            ) : (
                                <label className="flex flex-col gap-1 text-sm">
                                    Reason shown to the company
                                    <Input name="reason" required maxLength={500} />
                                </label>
                            )}
                            {Object.values(errors).map((error) => (
                                <p key={error} role="alert" className="text-sm text-destructive">
                                    {error}
                                </p>
                            ))}
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" type="button" />}>Close</DialogClose>
                                <Button type="submit" variant={accept ? 'default' : 'destructive'} loading={processing}>
                                    {title}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
