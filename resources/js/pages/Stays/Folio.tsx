import { Form, Head, Link, usePage } from '@inertiajs/react';
import { CalendarPlus, FileText, Lock, LockOpen, Receipt } from 'lucide-react';

import { FolioEInvoice, type FolioEInvoiceProps } from '@/components/pms/einvoice/folio-einvoice';
import { ApplyDiscountDialog } from '@/components/pms/folio/apply-discount-dialog';
import { FolioRowsTable } from '@/components/pms/folio/folio-rows-table';
import { type OpeningBalance, OpeningBalanceCard } from '@/components/pms/folio/opening-balance-card';
import { type FolioTaxOption, type FolioTaxWaiver, TaxWaiversCard } from '@/components/pms/folio/tax-actions';
import { PayOnlineDialog } from '@/components/pms/folio/pay-online-dialog';
import { PostChargeDialog } from '@/components/pms/folio/post-charge-dialog';
import { RecordPaymentDialog } from '@/components/pms/folio/record-payment-dialog';
import { RefundPaymentDialog } from '@/components/pms/folio/refund-payment-dialog';
import { VoidFolioDialog } from '@/components/pms/folio/void-folio-dialog';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type {
    BadgeData,
    ChargeItemOption,
    EnumOption,
    FolioDiscountOption,
    FolioPermissions,
    FolioStatement,
    PaymentMethodOption,
} from '@/types/pms';

type StayDetail = {
    id: number;
    reference: string;
    guestName: string;
    guestEmail: string | null;
    unitName: string;
    unitTypeName: string;
    ratePlanName: string;
    arrivalDate: string;
    departureDate: string;
    nights: number;
    stayLabel?: string;
    adults: number;
    status: BadgeData;
};

type Props = {
    einvoice?: FolioEInvoiceProps;
    stay: StayDetail;
    folio: FolioStatement;
    can: FolioPermissions;
    onlinePaymentsEnabled: boolean;
    businessDate: string;
    paymentPurposes: EnumOption[];
    chargeItems: ChargeItemOption[];
    discounts: FolioDiscountOption[];
    paymentMethods: PaymentMethodOption[];
    refundMethods: PaymentMethodOption[];
    taxes: FolioTaxOption[];
    taxWaivers: FolioTaxWaiver[];
    taxWaiverUrl: string;
    openingBalance: OpeningBalance | null;
    urls: {
        index: string;
        postNight: string;
        postCharge: string;
        discountQuote: string;
        applyDiscount: string;
        recordPayment: string;
        curlecOrder: string;
        closeFolio: string;
        voidFolio: string;
        invoice: string;
        nightAudit: string;
        creditRefund: string;
        manualFolio?: string;
    };
};

export default function Folio({
    einvoice,
    stay,
    folio,
    can,
    onlinePaymentsEnabled,
    businessDate,
    paymentPurposes,
    chargeItems,
    discounts,
    paymentMethods,
    refundMethods,
    taxes,
    taxWaivers,
    taxWaiverUrl,
    openingBalance,
    urls,
}: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError =
        page.props.errors?.night_charge ??
        page.props.errors?.folio ??
        page.props.errors?.line ??
        page.props.errors?.discount ??
        null;
    const defaultPayAmount = folio.balance && Number(folio.balance) > 0 ? folio.balance : '';

    return (
        <AppLayout
            title={`Folio · ${stay.reference}`}
            actions={
                <Link href={urls.index} className={buttonVariants({ variant: 'outline' })}>
                    Back to stays
                </Link>
            }
        >
            <Head title={`Folio ${stay.reference}`} />
            {actionError && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2.5 text-sm text-destructive-foreground"
                >
                    {actionError}
                </div>
            )}
            {folio.pendingOnlineRefundTotal && (
                <div
                    role="status"
                    className="rounded-lg border border-info/30 bg-info/10 px-4 py-2.5 text-sm tabular-nums text-foreground"
                >
                    Pending online refund of {folio.currency} {folio.pendingOnlineRefundTotal} waiting for Curlec
                    confirmation.
                </div>
            )}
            <Card>
                <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-1">
                        <div className="flex items-center gap-2">
                            <CardTitle>{stay.guestName}</CardTitle>
                            <StatusBadge badge={stay.status} />
                            <StatusBadge badge={folio.status} />
                        </div>
                        <CardDescription className="tabular-nums">
                            {stay.unitName} ({stay.unitTypeName}) · {stay.ratePlanName} · {stay.arrivalDate} →{' '}
                            {stay.stayLabel ?? `${stay.departureDate} (${stay.nights} nights)`}
                            {folio.number ? ` · Folio ${folio.number}` : ' · Folio created on first posting'}
                            {folio.invoiceNumber ? ` · Invoice ${folio.invoiceNumber}` : ''}
                        </CardDescription>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        {einvoice && <FolioEInvoice {...einvoice} />}
                        {can.postCharge && folio.canPostNext && folio.nextNightDate && (
                            <Form action={urls.postNight} method="post">
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="date" value={folio.nextNightDate ?? ''} />
                                        <Button type="submit" loading={processing}>
                                            <Receipt className="size-4" />
                                            Post night ({folio.nextNightDate})
                                        </Button>
                                    </>
                                )}
                            </Form>
                        )}
                        {can.postCharge && folio.isOpen && (
                            <PostChargeDialog
                                actionUrl={urls.postCharge}
                                currency={folio.currency}
                                businessDate={businessDate}
                                chargeItems={chargeItems}
                            />
                        )}
                        {can.discount && folio.isOpen && discounts.length > 0 && (
                            <ApplyDiscountDialog
                                quoteUrl={urls.discountQuote}
                                actionUrl={urls.applyDiscount}
                                currency={folio.currency}
                                discounts={discounts}
                                canSetAmounts={can.discountOpen}
                            />
                        )}
                        {can.nightAudit && !folio.canPostNext && folio.nextNightDate && folio.isOpen && (
                            <Link href={urls.nightAudit} className={buttonVariants({ variant: 'secondary' })}>
                                <CalendarPlus className="size-4" />
                                Run night audit
                            </Link>
                        )}
                        {can.recordPayment && folio.isOpen && (
                            <RecordPaymentDialog
                                actionUrl={urls.recordPayment}
                                currency={folio.currency}
                                defaultAmount={defaultPayAmount}
                                businessDate={businessDate}
                                purposes={paymentPurposes}
                                paymentMethods={paymentMethods}
                            />
                        )}
                        {can.recordPayment && folio.isOpen && (
                            <PayOnlineDialog
                                actionUrl={urls.curlecOrder}
                                currency={folio.currency}
                                projectedTotal={folio.projectedTotal}
                                enabled={onlinePaymentsEnabled}
                            />
                        )}
                        {can.refund && folio.isOpen && folio.balance && Number(folio.balance) < 0 && (
                            <RefundPaymentDialog
                                actionUrl={urls.creditRefund}
                                currency={folio.currency}
                                defaultAmount={folio.balance.replace('-', '')}
                                paymentMethod="credit"
                                canRefundOtherMethod={can.refundOtherMethod}
                                refundMethods={refundMethods}
                                title="Refund folio credit"
                                triggerLabel="Refund credit"
                            />
                        )}
                        {can.close && folio.canClose && (
                            <Form action={urls.closeFolio} method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="outline" loading={processing}>
                                        <Lock className="size-4" />
                                        Close folio
                                    </Button>
                                )}
                            </Form>
                        )}
                        {can.reopen && folio.canReopen && (
                            <Form action={urls.closeFolio} method="delete">
                                {({ processing }) => (
                                    <Button type="submit" variant="outline" loading={processing}>
                                        <LockOpen className="size-4" />
                                        Reopen folio
                                    </Button>
                                )}
                            </Form>
                        )}
                        {can.lineTaxes && folio.isOpen && urls.manualFolio && (
                            <Link href={urls.manualFolio} className={buttonVariants({ variant: 'outline' })}>
                                Manual Folio Editor
                            </Link>
                        )}
                        {can.voidFolio && folio.canVoid && <VoidFolioDialog actionUrl={urls.voidFolio} />}
                        {can.printInvoice && folio.canPrintInvoice && (
                            <Link href={urls.invoice} className={buttonVariants({ variant: 'outline' })}>
                                <FileText className="size-4" />
                                Print invoice
                            </Link>
                        )}
                    </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-6">
                    {can.recordPayment && folio.isOpen && !onlinePaymentsEnabled && (
                        <p className="text-xs text-muted-foreground">
                            Online payments are off: Curlec keys are not set.
                        </p>
                    )}
                    <div className="grid gap-4 sm:grid-cols-3">
                        <div className="rounded-lg border bg-muted/20 p-4">
                            <p className="text-xs text-muted-foreground">Balance ({folio.currency})</p>
                            <p className="mt-1 text-2xl font-semibold tabular-nums">{folio.balance ?? '—'}</p>
                        </div>
                        <div className="rounded-lg border bg-muted/20 p-4">
                            <p className="text-xs text-muted-foreground">Projected total ({folio.currency})</p>
                            <p className="mt-1 text-2xl font-semibold tabular-nums">{folio.projectedTotal}</p>
                        </div>
                        <div className="rounded-lg border bg-muted/20 p-4">
                            <p className="text-xs text-muted-foreground">Posted lines / Unposted nights</p>
                            <p className="mt-1 text-2xl font-semibold tabular-nums">
                                {folio.lineCount} / {folio.unpostedNights}
                            </p>
                        </div>
                    </div>
                    <FolioRowsTable
                        rows={folio.rows}
                        currency={folio.currency}
                        canRefundOtherMethod={can.refundOtherMethod}
                        refundMethods={refundMethods}
                        taxes={taxes}
                    />
                </CardContent>
            </Card>
            <OpeningBalanceCard opening={openingBalance} />
            <TaxWaiversCard url={taxWaiverUrl} taxes={taxes} waivers={taxWaivers} canWaive={can.waiveTax} />
        </AppLayout>
    );
}
