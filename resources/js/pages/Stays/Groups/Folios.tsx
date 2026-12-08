import { Form, Head, Link } from '@inertiajs/react';
import { PaymentProofReview, type ReviewProof, type ReviewMethod } from '@/components/pms/payment-proof-review';

import { ConfirmArAction } from '@/components/pms/city-ledger/confirm-action';
import { CityLedgerFolioActions, type CityLedgerFolio } from '@/components/pms/city-ledger/folio-actions';
import { GroupPayment, type GroupPaymentMethod } from '@/components/pms/stays/group-folio-payment';
import { MoveGroupCharges, SplitGroupCharge, type ScheduledMoveStay } from '@/components/pms/stays/group-folio-moves';
import { GroupFolioRouting, NewThirdPartyFolio } from '@/components/pms/stays/group-folio-routing';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { ComponentProps } from 'react';

type Props = Pick<ComponentProps<typeof GroupFolioRouting>, 'folios' | 'rules' | 'codes' | 'stays' | 'canTransfer'> &
    Pick<ComponentProps<typeof NewThirdPartyFolio>, 'guests' | 'companies'> & {
        paymentProofs?: ReviewProof[];
        proofMethods?: ReviewMethod[];
        group: { name: string | null; reference: string };
        groupUrl: string;
        canRecordPayment: boolean;
        paymentMethods: GroupPaymentMethod[];
        scheduledStays: ScheduledMoveStay[];
        cityLedgerFolios: Record<number, CityLedgerFolio>;
        propertyCode: string;
        currency: string;
        canInvoice: boolean;
        canViewInvoice: boolean;
        canCloseFolio: boolean;
        canReopenFolio: boolean;
        canReverseFolio: boolean;
    };

export default function Folios({
    group,
    paymentProofs,
    proofMethods,
    groupUrl,
    canTransfer,
    canRecordPayment,
    paymentMethods,
    folios,
    rules,
    codes,
    stays,
    guests,
    companies,
    scheduledStays,
    cityLedgerFolios,
    propertyCode,
    currency,
    canInvoice,
    canViewInvoice,
    canCloseFolio,
    canReopenFolio,
    canReverseFolio,
}: Props) {
    const title = group.name ?? group.reference;
    return (
        <AppLayout
            title={`${title} folios`}
            actions={
                <Link href={groupUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to reservation
                </Link>
            }
        >
            <Head title={`${title} folios`} />
            <PaymentProofReview
                title="Payment proofs"
                base={groupUrl + '/payment-proofs'}
                canReview={canRecordPayment}
                proofs={paymentProofs}
                methods={proofMethods}
                currency={currency}
            />
            {folios.map((folio) => (
                <Card key={folio.id}>
                    <CardHeader>
                        <CardTitle>
                            {folio.master_stay_group_id
                                ? 'Master folio'
                                : folio.stay_id
                                  ? 'Unit folio'
                                  : 'Third-party folio'}{' '}
                            · {folio.number}
                        </CardTitle>
                        <p className="text-sm text-muted-foreground">
                            {folio.payer ? `${folio.payer} · ` : ''}
                            {folio.status} · Balance {folio.balance}
                        </p>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        {folio.lines.length > 0 && (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Date</TableHead>
                                        <TableHead>Entry</TableHead>
                                        <TableHead className="text-right">Amount ({currency})</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {folio.lines.map((line) => (
                                        <TableRow key={line.id}>
                                            <TableCell>{line.posting_date}</TableCell>
                                            <TableCell>
                                                {line.description}
                                                {canReverseFolio &&
                                                    folio.status === 'open' &&
                                                    line.source_type === 'city_ledger' &&
                                                    !line.reversal_of_id &&
                                                    !folio.lines.some((entry) => entry.reversal_of_id === line.id) && (
                                                        <ConfirmArAction
                                                            url={`/p/${propertyCode}/folios/${folio.id}/lines/${line.id}/reversal`}
                                                            title="Reverse City ledger line"
                                                            description="Return the settled amount to this folio’s balance."
                                                            destructive
                                                        />
                                                    )}
                                                {canTransfer &&
                                                    folio.movable_line_ids.includes(line.id) &&
                                                    !folio.undoable_tax_line_ids?.includes(line.id) && (
                                                        <SplitGroupCharge
                                                            url={`${groupUrl}/folio-lines/${line.id}/splits`}
                                                            line={line}
                                                            folios={folios}
                                                        />
                                                    )}
                                                {canTransfer && folio.undoable_tax_line_ids?.includes(line.id) && (
                                                    <Form
                                                        action={`${groupUrl}/folios/${folio.id}/lines/${line.id}/tax-move/undo`}
                                                        method="post"
                                                        className="mt-1"
                                                    >
                                                        {({ processing }) => (
                                                            <Button size="sm" variant="outline" loading={processing}>
                                                                Undo tax move
                                                            </Button>
                                                        )}
                                                    </Form>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{line.amount}</TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                        {canRecordPayment && folio.status === 'open' && (
                            <GroupPayment folio={folio} groupUrl={groupUrl} methods={paymentMethods} />
                        )}
                        {cityLedgerFolios[folio.id] && (
                            <CityLedgerFolioActions
                                folio={folio}
                                cityLedger={cityLedgerFolios[folio.id]}
                                propertyCode={propertyCode}
                                currency={currency}
                                canInvoice={canInvoice}
                                canViewInvoice={canViewInvoice}
                                canClose={canCloseFolio}
                                canReopen={canReopenFolio}
                            />
                        )}
                    </CardContent>
                </Card>
            ))}
            {canTransfer && (
                <MoveGroupCharges url={`${groupUrl}/folio-moves`} folios={folios} scheduledStays={scheduledStays} />
            )}
            <GroupFolioRouting
                url={`${groupUrl}/routing-rules`}
                folios={folios}
                rules={rules}
                codes={codes}
                stays={stays}
                canTransfer={canTransfer}
            />
            {canTransfer && <NewThirdPartyFolio url={`${groupUrl}/folios`} guests={guests} companies={companies} />}
        </AppLayout>
    );
}
