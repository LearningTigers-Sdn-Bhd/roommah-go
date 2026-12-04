import { Form, Head, Link, usePage } from '@inertiajs/react';
import { CalendarPlus, Lock, LockOpen, Receipt } from 'lucide-react';

import { FolioRowsTable } from '@/components/pms/folio/folio-rows-table';
import { RecordPaymentDialog } from '@/components/pms/folio/record-payment-dialog';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData, EnumOption, FolioStatement } from '@/types/pms';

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
    adults: number;
    status: BadgeData;
};

type Props = {
    stay: StayDetail;
    folio: FolioStatement;
    businessDate: string;
    paymentPurposes: EnumOption[];
    urls: {
        index: string;
        postNight: string;
        recordPayment: string;
        closeFolio: string;
        advanceBusinessDate: string;
    };
};

export default function Folio({ stay, folio, businessDate, paymentPurposes, urls }: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError = page.props.errors?.night_charge ?? page.props.errors?.folio ?? page.props.errors?.line ?? null;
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
                            {stay.departureDate} ({stay.nights} nights)
                            {folio.number ? ` · Folio ${folio.number}` : ' · Folio created on first posting'}
                        </CardDescription>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        {folio.canPostNext && folio.nextNightDate && (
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
                        {!folio.canPostNext && folio.nextNightDate && folio.isOpen && (
                            <Form action={urls.advanceBusinessDate} method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="secondary" loading={processing}>
                                        <CalendarPlus className="size-4" />
                                        Advance business date (+1 day)
                                    </Button>
                                )}
                            </Form>
                        )}
                        {folio.isOpen && (
                            <RecordPaymentDialog
                                actionUrl={urls.recordPayment}
                                currency={folio.currency}
                                defaultAmount={defaultPayAmount}
                                businessDate={businessDate}
                                purposes={paymentPurposes}
                            />
                        )}
                        {folio.canClose && (
                            <Form action={urls.closeFolio} method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="outline" loading={processing}>
                                        <Lock className="size-4" />
                                        Close folio
                                    </Button>
                                )}
                            </Form>
                        )}
                        {folio.canReopen && (
                            <Form action={urls.closeFolio} method="delete">
                                {({ processing }) => (
                                    <Button type="submit" variant="outline" loading={processing}>
                                        <LockOpen className="size-4" />
                                        Reopen folio
                                    </Button>
                                )}
                            </Form>
                        )}
                    </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-6">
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
                    <FolioRowsTable rows={folio.rows} currency={folio.currency} />
                </CardContent>
            </Card>
        </AppLayout>
    );
}
