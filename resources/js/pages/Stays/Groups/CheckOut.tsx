import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Row = {
    stay_id: number;
    reference: string;
    unit_name: string;
    guest_name: string;
    status: string;
    kind: 'ready' | 'money_to_settle' | 'departing_later' | 'cannot_check_out' | 'already_settled';
    departure_date: string;
    balance: string;
    held_payments: string;
};

type Props = {
    preview: {
        reference: string;
        group_name: string;
        master_folio_id: number | null;
        master_balance: string;
        master_settlement: { payer: string; currency: string; warning: string } | null;
        rows: Row[];
        payment_methods: { id: number; name: string; type: string }[];
    };
    checkOutUrl: string;
    groupUrl: string;
    canCollect: boolean;
    canRefund: boolean;
    canTransfer: boolean;
};

const selectClass = 'h-9 rounded-md border border-input bg-background px-2 text-sm';

export default function CheckOut({ preview, checkOutUrl, groupUrl, canCollect, canRefund, canTransfer }: Props) {
    const [key, setKey] = useState(() => crypto.randomUUID());
    const [settleMaster, setSettleMaster] = useState(false);
    const selectable = preview.rows.filter((r) => r.kind === 'ready' || r.kind === 'money_to_settle');
    const [selected, setSelected] = useState<Record<number, boolean>>(() =>
        Object.fromEntries(selectable.map((r) => [r.stay_id, true])),
    );
    const [choices, setChoices] = useState<Record<number, { choice: string; methodId: string; reference: string }>>(
        () =>
            Object.fromEntries(
                selectable.map((r) => {
                    const num = Number(r.balance);
                    const def =
                        num > 0 ? (canCollect ? 'collect' : canTransfer ? 'move' : '') : num < 0 ? 'refund' : '';
                    return [
                        r.stay_id,
                        { choice: def, methodId: String(preview.payment_methods[0]?.id ?? ''), reference: '' },
                    ];
                }),
            ),
    );

    const payloadRows = selectable
        .filter((r) => selected[r.stay_id])
        .map((r) => {
            const cfg = choices[r.stay_id] ?? { choice: '', methodId: '', reference: '' };
            const absBal = Math.abs(Number(r.balance)).toFixed(2);
            return {
                stay_id: r.stay_id,
                choice: cfg.choice,
                payment_method_id: cfg.choice === 'collect' && cfg.methodId ? Number(cfg.methodId) : null,
                reference: cfg.reference,
                amount: cfg.choice === 'collect' || cfg.choice === 'refund' ? absBal : '',
            };
        });
    const masterAfterMoves = selectable.reduce((balance, row) => {
        if (selected[row.stay_id] && choices[row.stay_id]?.choice === 'move') {
            return balance + Number(row.balance) + Number(row.held_payments);
        }
        return balance;
    }, Number(preview.master_balance));
    const masterSettlement = masterAfterMoves > 0 ? preview.master_settlement : null;

    return (
        <AppLayout
            title={`Group check-out · ${preview.group_name}`}
            actions={
                <Link href={groupUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to group
                </Link>
            }
        >
            <Head title={`Group check-out · ${preview.group_name}`} />
            <Card>
                <CardHeader>
                    <CardTitle>{preview.reference}</CardTitle>
                    <CardDescription>
                        Check out ready stays and settle balances in one transaction. Master balance:{' '}
                        {preview.master_balance}.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={checkOutUrl}
                        method="post"
                        className="grid gap-4"
                        transform={() => ({
                            idempotency_key: key,
                            rows: payloadRows,
                            settle_master: masterSettlement !== null && settleMaster,
                        })}
                        onSuccess={() => {
                            setKey(crypto.randomUUID());
                            setSettleMaster(false);
                        }}
                    >
                        {({ processing, errors }) => (
                            <>
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead />
                                            <TableHead>Unit</TableHead>
                                            <TableHead>Guest</TableHead>
                                            <TableHead className="text-right">Balance</TableHead>
                                            <TableHead>Settle</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {preview.rows.map((row) => {
                                            const isSel = row.kind === 'ready' || row.kind === 'money_to_settle';
                                            const bal = Number(row.balance);
                                            const cfg = choices[row.stay_id];
                                            return (
                                                <TableRow key={row.stay_id}>
                                                    <TableCell>
                                                        {isSel && (
                                                            <input
                                                                type="checkbox"
                                                                checked={Boolean(selected[row.stay_id])}
                                                                onChange={(e) =>
                                                                    setSelected((prev) => ({
                                                                        ...prev,
                                                                        [row.stay_id]: e.target.checked,
                                                                    }))
                                                                }
                                                            />
                                                        )}
                                                    </TableCell>
                                                    <TableCell>{row.unit_name || row.reference}</TableCell>
                                                    <TableCell>{row.guest_name}</TableCell>
                                                    <TableCell className="text-right tabular-nums">
                                                        {row.balance}
                                                    </TableCell>
                                                    <TableCell>
                                                        {!isSel ? (
                                                            <span className="text-xs text-muted-foreground capitalize">
                                                                {row.kind.replaceAll('_', ' ')}
                                                            </span>
                                                        ) : bal === 0 ? (
                                                            <span className="text-xs text-muted-foreground">
                                                                Nothing to settle
                                                            </span>
                                                        ) : (
                                                            <div className="flex flex-wrap gap-2">
                                                                <select
                                                                    className={selectClass}
                                                                    value={cfg?.choice ?? ''}
                                                                    onChange={(e) =>
                                                                        setChoices((prev) => ({
                                                                            ...prev,
                                                                            [row.stay_id]: {
                                                                                ...prev[row.stay_id],
                                                                                choice: e.target.value,
                                                                            },
                                                                        }))
                                                                    }
                                                                >
                                                                    {bal > 0 && canCollect && (
                                                                        <option value="collect">Collect</option>
                                                                    )}
                                                                    {bal > 0 &&
                                                                        canTransfer &&
                                                                        preview.master_folio_id && (
                                                                            <option value="move">
                                                                                Add to group bill
                                                                            </option>
                                                                        )}
                                                                    {bal < 0 && canRefund && (
                                                                        <option value="refund">Refund credit</option>
                                                                    )}
                                                                </select>
                                                                {cfg?.choice === 'collect' && (
                                                                    <>
                                                                        <select
                                                                            className={selectClass}
                                                                            value={cfg.methodId}
                                                                            onChange={(e) =>
                                                                                setChoices((prev) => ({
                                                                                    ...prev,
                                                                                    [row.stay_id]: {
                                                                                        ...prev[row.stay_id],
                                                                                        methodId: e.target.value,
                                                                                    },
                                                                                }))
                                                                            }
                                                                        >
                                                                            {preview.payment_methods.map((m) => (
                                                                                <option key={m.id} value={m.id}>
                                                                                    {m.name}
                                                                                </option>
                                                                            ))}
                                                                        </select>
                                                                        <Input
                                                                            className="w-32"
                                                                            placeholder="Reference"
                                                                            value={cfg.reference}
                                                                            onChange={(e) =>
                                                                                setChoices((prev) => ({
                                                                                    ...prev,
                                                                                    [row.stay_id]: {
                                                                                        ...prev[row.stay_id],
                                                                                        reference: e.target.value,
                                                                                    },
                                                                                }))
                                                                            }
                                                                        />
                                                                    </>
                                                                )}
                                                            </div>
                                                        )}
                                                    </TableCell>
                                                </TableRow>
                                            );
                                        })}
                                    </TableBody>
                                </Table>
                                {masterSettlement && payloadRows.length > 0 && (
                                    <div className="grid gap-2 rounded-md border p-3 text-sm">
                                        <label className="flex items-center gap-2">
                                            <input
                                                type="checkbox"
                                                checked={settleMaster}
                                                onChange={(event) => setSettleMaster(event.target.checked)}
                                            />
                                            Send to City ledger after check-out
                                        </label>
                                        <p className="text-muted-foreground tabular-nums">
                                            {masterSettlement.payer} · Estimated invoice {masterSettlement.currency}{' '}
                                            {masterAfterMoves.toFixed(2)}
                                        </p>
                                        {settleMaster && masterSettlement.warning && (
                                            <p role="status" className="text-warning">
                                                {masterSettlement.warning}
                                            </p>
                                        )}
                                    </div>
                                )}
                                {Object.values(errors).map((error) => (
                                    <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                        {error}
                                    </p>
                                ))}
                                <Button className="w-fit" loading={processing} disabled={payloadRows.length === 0}>
                                    Check out selected ({payloadRows.length})
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
