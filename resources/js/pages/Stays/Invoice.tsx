import { Link } from '@inertiajs/react';

import { AppLayout } from '@/layouts/app-layout';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type InvoiceLine = {
    serviceDate: string;
    description: string;
    quantity: number;
    unitAmount: string;
    amount: string;
};

type InvoiceTaxRow = {
    name: string;
    amount: string;
};

type InvoicePaymentRow = {
    date: string;
    documentNo: string;
    method: string;
    description: string;
    amount: string;
};

type FolioInvoice = {
    invoiceNumber: string;
    folioNumber: string;
    closedDate: string;
    propertyName: string;
    letterhead: { lines: string[]; footer: string | null };
    currency: string;
    stayRef: string;
    guestName: string;
    unitName: string;
    arrivalDate: string;
    departureDate: string;
    charges: InvoiceLine[];
    taxes: InvoiceTaxRow[];
    payments: InvoicePaymentRow[];
    subtotal: string;
    taxTotal: string;
    total: string;
    paidTotal: string;
    balance: string;
};

type Props = {
    invoice: FolioInvoice;
    urls: { folio: string };
};

export default function StayInvoice({ invoice, urls }: Props) {
    return (
        <AppLayout
            title={`Invoice ${invoice.invoiceNumber}`}
            actions={
                <a href="?format=pdf" className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    Download PDF
                </a>
            }
        >
            <div className="mx-auto max-w-3xl space-y-6">
                <div className="flex items-center justify-between">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">Invoice {invoice.invoiceNumber}</h1>
                        <p className="text-sm text-muted-foreground">
                            {invoice.propertyName} · Folio {invoice.folioNumber} · Closed {invoice.closedDate}
                        </p>
                        {invoice.letterhead.lines.map((row, i) => (
                            <p key={i} className="text-sm text-muted-foreground">
                                {row}
                            </p>
                        ))}
                    </div>
                    <Button variant="outline" render={<Link href={urls.folio} />}>
                        Back to folio
                    </Button>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">
                            {invoice.guestName} · {invoice.stayRef} · {invoice.unitName} ({invoice.arrivalDate} to{' '}
                            {invoice.departureDate})
                        </CardTitle>
                    </CardHeader>
                    <CardContent className="space-y-4">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Date</TableHead>
                                    <TableHead>Description</TableHead>
                                    <TableHead className="text-right">Qty</TableHead>
                                    <TableHead className="text-right">Amount ({invoice.currency})</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {invoice.charges.map((line, i) => (
                                    <TableRow key={`${line.serviceDate}-${i}`}>
                                        <TableCell>{line.serviceDate}</TableCell>
                                        <TableCell>{line.description}</TableCell>
                                        <TableCell className="text-right">{line.quantity}</TableCell>
                                        <TableCell className="text-right tabular-nums">{line.amount}</TableCell>
                                    </TableRow>
                                ))}
                                {invoice.taxes.map((tax) => (
                                    <TableRow key={tax.name}>
                                        <TableCell />
                                        <TableCell className="text-muted-foreground">{tax.name}</TableCell>
                                        <TableCell />
                                        <TableCell className="text-right tabular-nums">{tax.amount}</TableCell>
                                    </TableRow>
                                ))}
                                {invoice.payments.map((pay, i) => (
                                    <TableRow key={`${pay.documentNo}-${i}`}>
                                        <TableCell>{pay.date}</TableCell>
                                        <TableCell>
                                            {pay.description} {pay.documentNo ? `(${pay.documentNo})` : ''}
                                        </TableCell>
                                        <TableCell />
                                        <TableCell className="text-right tabular-nums">{pay.amount}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>

                        <div className="flex flex-col items-end gap-1 border-t pt-3 text-sm tabular-nums">
                            <div>
                                Subtotal: {invoice.currency} {invoice.subtotal}
                            </div>
                            <div>
                                Taxes: {invoice.currency} {invoice.taxTotal}
                            </div>
                            <div className="font-semibold">
                                Total: {invoice.currency} {invoice.total}
                            </div>
                            <div>
                                Paid: {invoice.currency} {invoice.paidTotal}
                            </div>
                            <div className="font-semibold">
                                Balance: {invoice.currency} {invoice.balance}
                            </div>
                        </div>
                        {invoice.letterhead.footer && (
                            <p className="border-t pt-3 text-sm">{invoice.letterhead.footer}</p>
                        )}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
