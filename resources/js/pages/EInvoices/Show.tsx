import { Form, Link } from '@inertiajs/react';

import { CommissionField, FinanceFormErrors, formatMoney } from '@/components/pms/commissions/commission-fields';
import {
    type EInvoiceDocument,
    einvoiceKinds,
    einvoiceStatuses,
    formatInvoiceTime,
} from '@/components/pms/einvoice/einvoice-labels';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Folio = {
    id: number;
    stay_id: number | null;
    event_id: number | null;
    number: string;
    amount: string;
    tax: string;
    total: string;
};
type Props = {
    document: EInvoiceDocument;
    notes: EInvoiceDocument[] | null;
    folios: Folio[] | null;
    base: string;
    currency: string;
    propertyCode: string;
    verificationUrl: string;
    requestKey: string;
    canManage: boolean;
    canCancel: boolean;
    ready: boolean;
    credited: string;
    cancellationPending: boolean;
};

export default function Show(props: Props) {
    const {
        document: doc,
        base,
        notes,
        folios,
        currency,
        propertyCode,
        verificationUrl,
        credited,
        cancellationPending,
    } = props;
    return (
        <AppLayout title={doc.number}>
            <Link className="text-sm underline" href={base}>
                E-invoices
            </Link>
            {doc.status_message && (
                <p className="rounded-lg border p-4 text-sm" role="status">
                    {doc.status_message}
                </p>
            )}
            {cancellationPending && (
                <p className="rounded-lg border p-4 text-sm">
                    Cancellation queued. The folio stays closed until MyInvois confirms it.
                </p>
            )}
            <Card>
                <CardHeader>
                    <CardTitle>
                        {einvoiceKinds[doc.kind]} · {einvoiceStatuses[doc.status]}
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <dl className="grid gap-3 text-sm sm:grid-cols-2">
                        <div>
                            <dt className="text-muted-foreground">Billed to</dt>
                            <dd>{doc.buyer_name}</dd>
                        </div>
                        <div>
                            <dt className="text-muted-foreground">Total</dt>
                            <dd>{formatMoney(doc.total, currency)}</dd>
                        </div>
                        {doc.month && (
                            <div>
                                <dt className="text-muted-foreground">Month</dt>
                                <dd>{doc.month.slice(0, 7)}</dd>
                            </div>
                        )}
                        {doc.uuid && (
                            <div>
                                <dt className="text-muted-foreground">LHDN reference</dt>
                                <dd className="break-all font-mono">{doc.uuid}</dd>
                            </div>
                        )}
                        {doc.validated_at && (
                            <div>
                                <dt className="text-muted-foreground">Validated</dt>
                                <dd>{formatInvoiceTime(doc.validated_at)}</dd>
                            </div>
                        )}
                        {doc.cancelled_at && (
                            <div>
                                <dt className="text-muted-foreground">Cancelled</dt>
                                <dd>{formatInvoiceTime(doc.cancelled_at)}</dd>
                            </div>
                        )}
                        {doc.sandbox && (
                            <div>
                                <dt className="text-muted-foreground">Environment</dt>
                                <dd>LHDN sandbox</dd>
                            </div>
                        )}
                        {doc.original_id && (
                            <div>
                                <dt className="text-muted-foreground">Reference document</dt>
                                <dd>
                                    <Link href={`${base}/${doc.original_id}`} className="underline">
                                        Original e-invoice
                                    </Link>
                                </dd>
                            </div>
                        )}
                    </dl>
                    {verificationUrl && (
                        <a
                            className="mt-4 inline-block text-sm underline"
                            href={verificationUrl}
                            target="_blank"
                            rel="noreferrer"
                        >
                            Verify in MyInvois
                        </a>
                    )}
                </CardContent>
            </Card>
            {props.canManage && <Actions {...props} />}
            {!!notes?.length && (
                <Card>
                    <CardHeader>
                        <CardTitle>Notes · {formatMoney(credited, currency)} credited</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-2">
                        {notes.map((note) => (
                            <Link className="text-sm underline" key={note.id} href={`${base}/${note.id}`}>
                                {note.number} · {formatMoney(note.total, currency)} · {einvoiceStatuses[note.status]}
                            </Link>
                        ))}
                    </CardContent>
                </Card>
            )}
            {!!folios?.length && (
                <Card>
                    <CardHeader>
                        <CardTitle>Included folios</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Folio</TableHead>
                                    <TableHead>Before tax</TableHead>
                                    <TableHead>Tax</TableHead>
                                    <TableHead>Total</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {folios.map((folio) => (
                                    <TableRow key={folio.id}>
                                        <TableCell>
                                            <Link
                                                className="underline"
                                                href={
                                                    folio.event_id
                                                        ? `/p/${propertyCode}/events/${folio.event_id}`
                                                        : `/p/${propertyCode}/stays/${folio.stay_id}/folio`
                                                }
                                            >
                                                {folio.number}
                                            </Link>
                                        </TableCell>
                                        <TableCell>{formatMoney(folio.amount, currency)}</TableCell>
                                        <TableCell>{formatMoney(folio.tax, currency)}</TableCell>
                                        <TableCell>{formatMoney(folio.total, currency)}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            )}
        </AppLayout>
    );
}

function Actions({ document: doc, base, ready, canCancel, requestKey, verificationUrl, cancellationPending }: Props) {
    const action = `${base}/${doc.id}`;
    return (
        <div className="grid gap-4">
            {!ready && (
                <p className="text-sm text-muted-foreground">
                    Complete setup for this document’s MyInvois environment to send changes.
                </p>
            )}
            <div className="flex flex-wrap gap-3">
                {['preparing', 'submitted', 'valid'].includes(doc.status) && (
                    <DocumentButton action={`${action}/refreshes`} disabled={!ready}>
                        Check status
                    </DocumentButton>
                )}
                {doc.folio_id && verificationUrl && (
                    <DocumentButton action={`${action}/emails`}>Email e-invoice to guest</DocumentButton>
                )}
            </div>
            {canCancel && !cancellationPending && (
                <Form action={`${action}/cancellations`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-wrap items-end gap-3">
                                <CommissionField label="Cancellation reason" name="reason" maxLength={300} required />
                                <Button variant="outline" type="submit" disabled={!ready || processing}>
                                    Cancel e-invoice
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
            {doc.status === 'valid' && !doc.original_id && !cancellationPending && (
                <Form action={`${action}/credit-notes`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-wrap items-end gap-3">
                                <input type="hidden" name="idempotency_key" value={requestKey} />
                                <CommissionField
                                    label="Amount including tax"
                                    name="amount"
                                    type="number"
                                    min="0.01"
                                    step="0.01"
                                    required
                                />
                                <label className="mb-2 text-sm">
                                    <input name="refunded" type="checkbox" value="true" /> Money was refunded
                                </label>
                                <Button variant="outline" type="submit" disabled={!ready || processing}>
                                    Issue credit or refund note
                                </Button>
                            </div>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            )}
        </div>
    );
}

function DocumentButton({ action, disabled, children }: { action: string; disabled?: boolean; children: string }) {
    return (
        <Form action={action} method="post">
            {({ errors, processing }) => (
                <>
                    <Button variant="outline" type="submit" disabled={disabled || processing}>
                        {children}
                    </Button>
                    <FinanceFormErrors errors={errors} />
                </>
            )}
        </Form>
    );
}
