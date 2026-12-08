import { Head, Link, router, usePage } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption, FolioStatement } from '@/types/pms';

type Option = { id: number; name: string };
type RowDraft = {
    key: string;
    type: 'charge' | 'payment' | 'refund';
    service_date: string;
    charge_item_id: string;
    description: string;
    quantity: string;
    amount: string;
    payment_method_id: string;
    purpose: string;
    reference: string;
};

type Props = {
    stay: { id: number; reference: string; arrivalDate: string; departureDate: string };
    folio: FolioStatement;
    businessDate: string;
    reasons: EnumOption[];
    paymentPurposes: EnumOption[];
    chargeItems: Option[];
    paymentMethods: Option[];
    postUrl: string;
    folioUrl: string;
};

function emptyRow(businessDate: string, idx: number): RowDraft {
    return {
        key: `row-${Date.now()}-${idx}`,
        type: 'charge',
        service_date: businessDate,
        charge_item_id: '',
        description: '',
        quantity: '1',
        amount: '',
        payment_method_id: '',
        purpose: 'settlement',
        reference: '',
    };
}

export default function ManualFolio({
    stay,
    folio,
    businessDate,
    reasons,
    paymentPurposes,
    chargeItems,
    paymentMethods,
    postUrl,
    folioUrl,
}: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const [reasonOption, setReasonOption] = useState('');
    const [reasonDetails, setReasonDetails] = useState('');
    const [closeFolio, setCloseFolio] = useState(false);
    const [rows, setRows] = useState<RowDraft[]>([emptyRow(businessDate, 0)]);
    const [submitting, setSubmitting] = useState(false);

    const updateRow = (index: number, patch: Partial<RowDraft>) =>
        setRows((prev) => prev.map((r, i) => (i === index ? { ...r, ...patch } : r)));

    const onSubmit = (e: FormEvent) => {
        e.preventDefault();
        setSubmitting(true);
        router.post(
            postUrl,
            {
                reason_option: reasonOption,
                reason_details: reasonDetails,
                close_folio: closeFolio,
                idempotency_key: crypto.randomUUID(),
                rows: rows.map((r) => ({
                    key: r.key,
                    type: r.type,
                    service_date: r.service_date,
                    charge_item_id: r.charge_item_id ? Number(r.charge_item_id) : null,
                    description: r.description,
                    quantity: Number(r.quantity || '1'),
                    amount: r.amount,
                    payment_method_id: r.payment_method_id ? Number(r.payment_method_id) : null,
                    purpose: r.purpose,
                    reference: r.reference || null,
                })),
            },
            { onFinish: () => setSubmitting(false) },
        );
    };

    const canPost =
        reasonOption !== '' && (reasonOption !== 'other' || reasonDetails.trim() !== '') && rows.length > 0;

    return (
        <AppLayout
            title={`Manual Folio Editor · ${stay.reference}`}
            actions={
                <Link href={folioUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to folio
                </Link>
            }
        >
            <Head title={`Manual Folio · ${stay.reference}`} />
            {page.props.errors?.manual_batch && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2.5 text-sm text-destructive-foreground"
                >
                    {page.props.errors.manual_batch}
                </div>
            )}
            <form onSubmit={onSubmit} className="flex flex-col gap-4">
                <Card>
                    <CardHeader>
                        <CardTitle>Manual Folio Editor</CardTitle>
                        <CardDescription>
                            Lines post today ({businessDate}) and keep the date you enter as their service date. Balance
                            now: {folio.currency} {folio.balance ?? '0.00'}.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-4 sm:grid-cols-2">
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="reason_option">Reason</Label>
                            <select
                                id="reason_option"
                                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                value={reasonOption}
                                onChange={(e) => setReasonOption(e.target.value)}
                            >
                                <option value="">Choose a reason</option>
                                {reasons.map((r) => (
                                    <option key={r.value} value={r.value}>
                                        {r.label}
                                    </option>
                                ))}
                            </select>
                        </div>
                        {reasonOption === 'other' && (
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="reason_details">Reason details</Label>
                                <Input
                                    id="reason_details"
                                    maxLength={500}
                                    value={reasonDetails}
                                    onChange={(e) => setReasonDetails(e.target.value)}
                                    placeholder="e.g. Guest paid cash to the night staff"
                                />
                            </div>
                        )}
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader className="flex flex-row items-center justify-between">
                        <CardTitle>New lines</CardTitle>
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            onClick={() => setRows((prev) => [...prev, emptyRow(businessDate, prev.length)])}
                        >
                            <Plus className="size-4" />
                            Add line
                        </Button>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3">
                        {rows.map((row, idx) => (
                            <div key={row.key} className="grid gap-2 rounded-lg border p-3 sm:grid-cols-6">
                                <select
                                    className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                                    value={row.type}
                                    onChange={(e) =>
                                        updateRow(idx, { type: e.target.value as RowDraft['type'] })
                                    }
                                >
                                    <option value="charge">Charge</option>
                                    <option value="payment">Payment</option>
                                </select>
                                <Input
                                    type="date"
                                    max={businessDate}
                                    value={row.service_date}
                                    onChange={(e) => updateRow(idx, { service_date: e.target.value })}
                                />
                                {row.type === 'charge' ? (
                                    <select
                                        className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                                        value={row.charge_item_id}
                                        onChange={(e) => updateRow(idx, { charge_item_id: e.target.value })}
                                    >
                                        <option value="">Free-text charge</option>
                                        {chargeItems.map((it) => (
                                            <option key={it.id} value={it.id}>
                                                {it.name}
                                            </option>
                                        ))}
                                    </select>
                                ) : (
                                    <select
                                        className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                                        value={row.payment_method_id}
                                        onChange={(e) => updateRow(idx, { payment_method_id: e.target.value })}
                                    >
                                        <option value="">Default method</option>
                                        {paymentMethods.map((m) => (
                                            <option key={m.id} value={m.id}>
                                                {m.name}
                                            </option>
                                        ))}
                                    </select>
                                )}
                                {row.type === 'charge' ? (
                                    <Input
                                        placeholder="Description"
                                        value={row.description}
                                        onChange={(e) => updateRow(idx, { description: e.target.value })}
                                    />
                                ) : (
                                    <select
                                        className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                                        value={row.purpose}
                                        onChange={(e) => updateRow(idx, { purpose: e.target.value })}
                                    >
                                        {paymentPurposes.map((p) => (
                                            <option key={p.value} value={p.value}>
                                                {p.label}
                                            </option>
                                        ))}
                                    </select>
                                )}
                                <Input
                                    placeholder="Amount"
                                    value={row.amount}
                                    onChange={(e) => updateRow(idx, { amount: e.target.value })}
                                />
                                <div className="flex items-center gap-2">
                                    {row.type === 'charge' ? (
                                        <Input
                                            type="number"
                                            min={1}
                                            value={row.quantity}
                                            onChange={(e) => updateRow(idx, { quantity: e.target.value })}
                                        />
                                    ) : (
                                        <Input
                                            placeholder="Reference"
                                            value={row.reference}
                                            onChange={(e) => updateRow(idx, { reference: e.target.value })}
                                        />
                                    )}
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        aria-label="Remove row"
                                        onClick={() => setRows((prev) => prev.filter((_, i) => i !== idx))}
                                    >
                                        <Trash2 className="size-4" />
                                    </Button>
                                </div>
                            </div>
                        ))}
                        <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
                            <label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={closeFolio}
                                    onChange={(e) => setCloseFolio(e.target.checked)}
                                />
                                Close folio after posting
                            </label>
                            <Button type="submit" disabled={!canPost || submitting} loading={submitting}>
                                Post {rows.length} line{rows.length === 1 ? '' : 's'}
                            </Button>
                        </div>
                    </CardContent>
                </Card>
            </form>
        </AppLayout>
    );
}
