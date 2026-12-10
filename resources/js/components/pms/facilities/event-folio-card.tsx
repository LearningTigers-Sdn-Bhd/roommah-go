import { Form } from '@inertiajs/react';
import { Lock, LockOpen } from 'lucide-react';

import { FolioEInvoice, type FolioEInvoiceProps } from '@/components/pms/einvoice/folio-einvoice';
import { FolioRowsTable } from '@/components/pms/folio/folio-rows-table';
import { PostChargeDialog } from '@/components/pms/folio/post-charge-dialog';
import { RecordPaymentDialog } from '@/components/pms/folio/record-payment-dialog';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import type { ChargeItemOption, EnumOption, FolioStatement, PaymentMethodOption } from '@/types/pms';

type Props = {
    folio: FolioStatement;
    einvoice: FolioEInvoiceProps | null;
    businessDate: string;
    chargeItems: ChargeItemOption[];
    paymentMethods: PaymentMethodOption[];
    paymentPurposes: EnumOption[];
    can: {
        postCharge: boolean;
        recordPayment: boolean;
        close: boolean;
        reopen: boolean;
        settleCityLedger: boolean;
    };
    urls: {
        postCharge: string;
        payment: string;
        close: string;
        reopen: string;
        cityLedger: string;
    };
};

export function EventFolioCard({
    folio,
    einvoice,
    businessDate,
    chargeItems,
    paymentMethods,
    paymentPurposes,
    can,
    urls,
}: Props) {
    const defaultPayAmount = folio.balance && Number(folio.balance) > 0 ? folio.balance : '';

    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3">
                <div className="flex flex-col gap-1">
                    <div className="flex items-center gap-2">
                        <CardTitle>Event folio</CardTitle>
                        <StatusBadge badge={folio.status} />
                    </div>
                    <CardDescription className="tabular-nums">
                        {folio.number}
                        {folio.invoiceNumber ? ` · Invoice ${folio.invoiceNumber}` : ''}
                    </CardDescription>
                </div>
                <div className="flex flex-wrap gap-2">
                    {can.postCharge && folio.isOpen && (
                        <PostChargeDialog
                            actionUrl={urls.postCharge}
                            currency={folio.currency}
                            businessDate={businessDate}
                            chargeItems={chargeItems}
                        />
                    )}
                    {can.recordPayment && folio.isOpen && (
                        <RecordPaymentDialog
                            actionUrl={urls.payment}
                            currency={folio.currency}
                            defaultAmount={defaultPayAmount}
                            businessDate={businessDate}
                            purposes={paymentPurposes}
                            paymentMethods={paymentMethods}
                        />
                    )}
                    {can.settleCityLedger && folio.isOpen && folio.balance && Number(folio.balance) > 0 && (
                        <Form action={urls.cityLedger} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Settle to City ledger
                                </Button>
                            )}
                        </Form>
                    )}
                    {einvoice && <FolioEInvoice {...einvoice} />}
                    {can.close && folio.canClose && (
                        <Form action={urls.close} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    <Lock className="size-4" aria-hidden="true" />
                                    Close folio
                                </Button>
                            )}
                        </Form>
                    )}
                    {can.reopen && folio.canReopen && (
                        <Form action={urls.reopen} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    <LockOpen className="size-4" aria-hidden="true" />
                                    Reopen folio
                                </Button>
                            )}
                        </Form>
                    )}
                </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="rounded-lg border bg-muted/20 p-3">
                        <p className="text-xs text-muted-foreground">Balance ({folio.currency})</p>
                        <p className="mt-1 text-xl font-semibold tabular-nums">{folio.balance ?? '0.00'}</p>
                    </div>
                    <div className="rounded-lg border bg-muted/20 p-3">
                        <p className="text-xs text-muted-foreground">Projected total ({folio.currency})</p>
                        <p className="mt-1 text-xl font-semibold tabular-nums">{folio.projectedTotal}</p>
                    </div>
                </div>
                <FolioRowsTable
                    rows={folio.rows}
                    currency={folio.currency}
                    canRefundOtherMethod={false}
                    refundMethods={[]}
                    taxes={[]}
                />
            </CardContent>
        </Card>
    );
}
