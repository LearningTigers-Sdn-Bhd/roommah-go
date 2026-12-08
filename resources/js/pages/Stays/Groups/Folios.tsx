import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import {
    MoveGroupCharges,
    SplitGroupCharge,
    type ScheduledMoveStay,
} from '@/components/pms/stays/group-folio-moves';
import { GroupFolioRouting, NewThirdPartyFolio, type RoutingFolio } from '@/components/pms/stays/group-folio-routing';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { ComponentProps } from 'react';

type Props = Pick<ComponentProps<typeof GroupFolioRouting>, 'folios' | 'rules' | 'codes' | 'stays' | 'canTransfer'> &
    Pick<ComponentProps<typeof NewThirdPartyFolio>, 'guests' | 'companies'> & {
        group: { name: string | null; reference: string };
        groupUrl: string;
        canRecordPayment: boolean;
        paymentMethods: { id: number; name: string; type: string }[];
        scheduledStays: ScheduledMoveStay[];
    };

export default function Folios({
    group,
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
                                        <TableHead className="text-right">Amount</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {folio.lines.map((line) => (
                                        <TableRow key={line.id}>
                                            <TableCell>{line.posting_date}</TableCell>
                                            <TableCell>
                                                {line.description}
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
                    </CardContent>
                </Card>
            ))}
            {canTransfer && (
                <MoveGroupCharges
                    url={`${groupUrl}/folio-moves`}
                    folios={folios}
                    scheduledStays={scheduledStays}
                />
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

function GroupPayment({
    folio,
    groupUrl,
    methods,
}: {
    folio: RoutingFolio;
    groupUrl: string;
    methods: Props['paymentMethods'];
}) {
    const [key, setKey] = useState(() => crypto.randomUUID());
    return (
        <details className="rounded-md border p-3">
            <summary className="cursor-pointer text-sm font-medium">Record payment</summary>
            <Form
                action={`${groupUrl}/folios/${folio.id}/payments`}
                className="mt-3 grid max-w-xl gap-3"
                method="post"
                resetOnSuccess
                onSuccess={() => setKey(crypto.randomUUID())}
            >
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="idempotency_key" value={key} />
                        <input type="hidden" name="purpose" value="advance" />
                        <label className="grid gap-1.5 text-sm">
                            Amount
                            <Input name="amount" type="number" min="0.01" step="0.01" required />
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Payment method
                            <select
                                name="payment_method_id"
                                className="h-9 rounded-md border border-input bg-background px-2"
                            >
                                <option value="">Cash</option>
                                {methods
                                    .filter((method) =>
                                        ['cash', 'card', 'bank_transfer', 'e_wallet'].includes(method.type),
                                    )
                                    .map((method) => (
                                        <option key={method.id} value={method.id}>
                                            {method.name}
                                        </option>
                                    ))}
                            </select>
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Reference
                            <Input name="reference" maxLength={100} />
                        </label>
                        {Object.values(errors).map((error) => (
                            <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                {error}
                            </p>
                        ))}
                        <Button className="w-fit" loading={processing}>
                            Record payment
                        </Button>
                    </>
                )}
            </Form>
        </details>
    );
}
