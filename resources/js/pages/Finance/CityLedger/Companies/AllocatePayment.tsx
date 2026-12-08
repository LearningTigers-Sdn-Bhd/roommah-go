import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { ConfirmArAction } from '@/components/pms/city-ledger/confirm-action';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    payment: { receipt_number: string | null; voided_at: string | null };
    invoices: { id: number; number: string; due_on: string; balance: string }[];
    unallocated: string;
    currency: string;
    paymentsUrl: string;
    url: string;
};

export default function AllocatePayment({ payment, invoices, unallocated, currency, paymentsUrl, url }: Props) {
    const form = useForm<{ allocations: { ar_invoice_id: number; amount: string }[] }>({
        allocations: invoices.map(({ id }) => ({ ar_invoice_id: id, amount: '' })),
    });
    const title = payment.receipt_number ? `Allocate ${payment.receipt_number}` : 'Allocate payment';
    const available = !payment.voided_at && Number(unallocated) > 0 && invoices.length > 0;

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.transform(({ allocations }) => ({
            allocations: allocations.filter(({ amount }) => amount.trim() !== ''),
        }));
        form.post(url);
    }

    return (
        <AppLayout title={title}>
            <Head title={title} />
            <Link href={paymentsUrl} className={buttonVariants({ variant: 'outline', className: 'self-start' })}>
                Company payments
            </Link>
            <Card>
                <CardHeader className="flex flex-wrap items-center justify-between gap-3">
                    <div className="grid gap-1">
                        <CardTitle>Open invoices</CardTitle>
                        <p className="text-sm text-muted-foreground tabular-nums">
                            Unallocated {currency} {unallocated}
                        </p>
                    </div>
                    {available && (
                        <ConfirmArAction
                            title="Allocate to oldest invoices"
                            url={`${url.replace(/\/allocations$/, '')}/auto-allocations`}
                            description="Apply this payment in due-date order and keep any remainder as company credit."
                        />
                    )}
                </CardHeader>
                {available ? (
                    <form onSubmit={submit}>
                        <CardContent className="divide-y border-y">
                            {invoices.map((invoice, index) => (
                                <div
                                    key={invoice.id}
                                    className="grid items-center gap-3 py-3 tabular-nums sm:grid-cols-3"
                                >
                                    <div className="grid gap-1">
                                        <span className="font-mono">{invoice.number}</span>
                                        <span className="text-sm text-muted-foreground">Due {invoice.due_on}</span>
                                    </div>
                                    <p className="text-sm">
                                        Balance {currency} {invoice.balance}
                                    </p>
                                    <div className="grid gap-1">
                                        <Label htmlFor={`amount-${invoice.id}`}>Allocate ({currency})</Label>
                                        <Input
                                            id={`amount-${invoice.id}`}
                                            aria-label={`Allocate ${currency} to invoice ${invoice.number}`}
                                            inputMode="decimal"
                                            value={form.data.allocations[index]?.amount ?? ''}
                                            onChange={(event) => {
                                                const amount = event.target.value;
                                                form.setData(
                                                    'allocations',
                                                    form.data.allocations.map((line) =>
                                                        line.ar_invoice_id === invoice.id ? { ...line, amount } : line,
                                                    ),
                                                );
                                            }}
                                        />
                                    </div>
                                </div>
                            ))}
                        </CardContent>
                        <CardContent className="flex flex-col items-start gap-3 pt-4">
                            {Object.values(form.errors).map((error) => (
                                <p key={error} role="alert" className="text-sm text-destructive">
                                    {error}
                                </p>
                            ))}
                            <Button type="submit" loading={form.processing}>
                                Allocate payment
                            </Button>
                        </CardContent>
                    </form>
                ) : (
                    <CardContent className="text-sm text-muted-foreground">
                        {payment.voided_at
                            ? 'This payment has been voided.'
                            : Number(unallocated) <= 0
                              ? 'This payment has been fully allocated.'
                              : 'There are no open invoices.'}
                    </CardContent>
                )}
            </Card>
        </AppLayout>
    );
}
