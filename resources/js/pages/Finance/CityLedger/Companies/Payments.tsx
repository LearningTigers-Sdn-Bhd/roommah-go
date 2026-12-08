import { Link } from '@inertiajs/react';
import { PaymentProofReview, type ReviewProof, type ReviewMethod } from '@/components/pms/payment-proof-review';

import { CompanyLayout } from '@/components/pms/city-ledger/company-layout';
import { ConfirmArAction } from '@/components/pms/city-ledger/confirm-action';
import { InvoicePagination } from '@/components/pms/city-ledger/invoice-pagination';
import { RecordArPaymentDialog, type ArPaymentMethod } from '@/components/pms/city-ledger/record-ar-payment-dialog';
import type { CompanyDetail, CompanyUrls } from '@/components/pms/city-ledger/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { BadgeData } from '@/types/pms';

type Payment = {
    id: number;
    display_number: string;
    has_receipt: boolean;
    received_on: string;
    method: string;
    reference: string | null;
    amount: string;
    unallocated: string;
    status_badge: BadgeData;
    voided_at: string | null;
    has_allocations: boolean;
};

type Props = {
    paymentProofs?: ReviewProof[];
    proofMethods?: ReviewMethod[];
    company: CompanyDetail;
    urls: CompanyUrls;
    payments: Payment[];
    balance: string;
    currency: string;
    businessDate: string;
    methods: ArPaymentMethod[];
    canManage: boolean;
    canRecord: boolean;
    canAllocate: boolean;
    page: number;
    more: boolean;
};

export default function Payments({
    company,
    paymentProofs,
    proofMethods,
    urls,
    payments,
    balance,
    currency,
    businessDate,
    methods,
    canManage,
    canRecord,
    canAllocate,
    page,
    more,
}: Props) {
    return (
        <CompanyLayout tab="payments" company={company} urls={urls} canManage={canManage}>
            <PaymentProofReview
                title="Payment slips"
                base={urls.paymentSlips}
                canReview={canRecord}
                proofs={paymentProofs}
                methods={proofMethods}
                currency={currency}
            />
            <Card>
                <CardHeader className="flex flex-wrap items-center justify-between gap-3">
                    <div className="grid gap-1">
                        <CardTitle>Payments</CardTitle>
                        <p className="text-sm text-muted-foreground tabular-nums">
                            Account balance {currency} {balance}
                        </p>
                    </div>
                    {canRecord && (
                        <RecordArPaymentDialog
                            url={urls.payments}
                            currency={currency}
                            businessDate={businessDate}
                            methods={methods}
                        />
                    )}
                </CardHeader>
                {canRecord && methods.length === 0 && (
                    <CardContent className="text-sm text-muted-foreground">
                        Set up an active payment method to record payments.
                    </CardContent>
                )}
                {payments.length === 0 ? (
                    <CardContent className="text-sm text-muted-foreground">No payments recorded.</CardContent>
                ) : (
                    <Table className="tabular-nums">
                        <TableHeader>
                            <TableRow>
                                <TableHead>Receipt</TableHead>
                                <TableHead>Received on</TableHead>
                                <TableHead>Method</TableHead>
                                <TableHead>Reference</TableHead>
                                <TableHead className="text-right">Amount ({currency})</TableHead>
                                <TableHead className="text-right">Unallocated ({currency})</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Actions</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {payments.map((payment) => {
                                const url = `${urls.payments}/${payment.id}`;
                                return (
                                    <TableRow key={payment.id}>
                                        <TableCell className="font-mono">{payment.display_number}</TableCell>
                                        <TableCell>{payment.received_on}</TableCell>
                                        <TableCell>{payment.method}</TableCell>
                                        <TableCell>{payment.reference ?? '—'}</TableCell>
                                        <TableCell className="text-right">{payment.amount}</TableCell>
                                        <TableCell className="text-right">{payment.unallocated}</TableCell>
                                        <TableCell>
                                            <StatusBadge badge={payment.status_badge} />
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex flex-wrap gap-2">
                                                {canAllocate &&
                                                    !payment.voided_at &&
                                                    Number(payment.unallocated) > 0 && (
                                                        <Link
                                                            href={`${url}/allocations/create`}
                                                            className={buttonVariants({
                                                                variant: 'outline',
                                                                size: 'sm',
                                                            })}
                                                        >
                                                            Allocate
                                                        </Link>
                                                    )}
                                                {payment.has_receipt && (
                                                    <a
                                                        href={`${url}/receipt`}
                                                        className={buttonVariants({ variant: 'outline', size: 'sm' })}
                                                    >
                                                        Receipt PDF
                                                    </a>
                                                )}
                                                {canRecord && !payment.voided_at && !payment.has_allocations && (
                                                    <ConfirmArAction
                                                        url={`${url}/void`}
                                                        title="Void payment"
                                                        description={`Void ${payment.display_number} and remove its credit from the account.`}
                                                        destructive
                                                    />
                                                )}
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                )}
            </Card>
            <InvoicePagination page={page} more={more} href={(next) => `${urls.payments}?page=${next}`} />
            <Card>
                <CardHeader>
                    <CardTitle>Payment slips</CardTitle>
                </CardHeader>
                <CardContent className="text-sm text-muted-foreground">No slips to check.</CardContent>
            </Card>
        </CompanyLayout>
    );
}
