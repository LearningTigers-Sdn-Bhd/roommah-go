import { Form, Link } from '@inertiajs/react';

import { bookingMoney } from '@/components/pms/booking/booking-api';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';

import { StayPayment } from './stay-payment';

type RequestAction = { url?: string; status?: string; resolution?: string };

export type StayActions = {
    amountDue?: string;
    holdEndsAt?: string;
    paymentUrl?: string;
    testPayment?: boolean;
    checkInUrl?: string;
    checkout?: RequestAction;
    refund?: RequestAction;
    invoiceUrl?: string;
    invoice: { status?: string; verificationUrl?: string };
};

export function ConciergeStayActions({
    actions,
    currency,
    propertyName,
}: {
    actions: StayActions;
    currency: string;
    propertyName: string;
}) {
    const { amountDue, holdEndsAt, paymentUrl, testPayment, checkInUrl, checkout, refund, invoiceUrl, invoice } =
        actions;

    return (
        <>
            {amountDue && (
                <Card>
                    <CardHeader>
                        <CardTitle>Payment due</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col items-start gap-3">
                        <p className="tabular-nums">{bookingMoney(currency, amountDue)}</p>
                        {holdEndsAt && (
                            <p className="text-sm text-muted-foreground">
                                Pay by {holdEndsAt} local time to keep your unit.
                            </p>
                        )}
                        {paymentUrl ? (
                            <StayPayment url={paymentUrl} propertyName={propertyName} testPayment={testPayment} />
                        ) : (
                            <p className="text-sm text-muted-foreground">Contact your host to pay this balance.</p>
                        )}
                    </CardContent>
                </Card>
            )}
            {checkInUrl && (
                <Card>
                    <CardHeader>
                        <CardTitle>Check in</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Form action={checkInUrl} method="post" className="flex flex-col items-start gap-2">
                            {({ processing, errors }) => (
                                <>
                                    <p className="text-sm text-muted-foreground">
                                        Add your ID and sign your registration card before checking in.
                                    </p>
                                    <Button type="submit" loading={processing}>
                                        Check in
                                    </Button>
                                    {errors.check_in && (
                                        <p role="alert" className="text-sm text-destructive">
                                            {errors.check_in}
                                        </p>
                                    )}
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            )}
            {checkout && <GuestStayRequest action={checkout} heading="Check-out request" id="request_check_out" />}
            {refund && <GuestStayRequest action={refund} heading="Refund request" id="request_refund" />}
            {(invoiceUrl || invoice.status) && (
                <Card>
                    <CardHeader>
                        <CardTitle>E-invoice</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col items-start gap-2">
                        {invoice.status && <p className="text-sm">{invoice.status}</p>}
                        {invoiceUrl && (
                            <Link href={invoiceUrl} className={buttonVariants({ variant: 'outline' })}>
                                Request an e-invoice
                            </Link>
                        )}
                        {invoice.verificationUrl && (
                            <a
                                href={invoice.verificationUrl}
                                className={buttonVariants({ variant: 'outline' })}
                                target="_blank"
                                rel="noreferrer"
                            >
                                View in MyInvois
                            </a>
                        )}
                    </CardContent>
                </Card>
            )}
        </>
    );
}

function GuestStayRequest({
    action,
    heading,
    id,
}: {
    action: RequestAction;
    heading: string;
    id: 'request_check_out' | 'request_refund';
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>{heading}</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
                {action.status && <p className="text-sm">Status: {action.status}</p>}
                {action.resolution && <p className="whitespace-pre-line text-sm">{action.resolution}</p>}
                {action.url && (
                    <Form action={action.url} method="post" className="flex flex-col items-start gap-2">
                        {({ processing, errors }) => (
                            <>
                                <Label htmlFor={id}>
                                    {id === 'request_refund' ? 'Reason for refund' : 'Note to your host (optional)'}
                                </Label>
                                <textarea
                                    id={id}
                                    name="details"
                                    rows={2}
                                    maxLength={1000}
                                    required={id === 'request_refund'}
                                    className="w-full rounded-md border bg-background p-2 text-sm"
                                />
                                <Button type="submit" loading={processing} variant="outline">
                                    Send request
                                </Button>
                                {(errors[id] || errors.details) && (
                                    <p role="alert" className="text-sm text-destructive">
                                        {errors[id] || errors.details}
                                    </p>
                                )}
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
