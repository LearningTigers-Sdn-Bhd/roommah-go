import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

export type FolioTaxOption = { id: number; name: string; waivable: boolean; inclusive: boolean };
export type FolioTaxWaiver = {
    taxId: number;
    name: string;
    reason: 'paid_elsewhere' | 'guest_receipt';
    paidTo: string | null;
    reference: string;
    removeUrl: string;
};

function FieldError({ message }: { message?: string }) {
    return message ? (
        <p role="alert" className="text-sm text-destructive-foreground">
            {message}
        </p>
    ) : null;
}

export function RemoveLineTax({ url }: { url: string }) {
    return (
        <Form action={url} method="delete" options={{ preserveScroll: true }}>
            {({ processing }) => (
                <Button type="submit" size="sm" variant="ghost" loading={processing}>
                    Remove tax
                </Button>
            )}
        </Form>
    );
}

export function AddLineTax({ url, taxes }: { url: string; taxes: FolioTaxOption[] }) {
    const [key, setKey] = useState(() => crypto.randomUUID());
    const addable = taxes.filter((tax) => !tax.inclusive);
    if (addable.length === 0) return null;
    return (
        <details className="text-left text-sm">
            <summary className="cursor-pointer px-2 text-muted-foreground">Add tax</summary>
            <Form
                action={url}
                method="post"
                className="mt-2 grid gap-1.5"
                transform={(data) => ({ ...data, key })}
                onSuccess={() => setKey(crypto.randomUUID())}
                options={{ preserveScroll: true }}
            >
                {({ processing, errors }) => (
                    <>
                        {addable.map((tax) => (
                            <label key={tax.id} className="flex items-center gap-2">
                                <input type="checkbox" name="tax_ids[]" value={tax.id} />
                                {tax.name}
                            </label>
                        ))}
                        <FieldError message={errors.tax_ids} />
                        <Button size="sm" className="w-fit" loading={processing}>
                            Add tax
                        </Button>
                    </>
                )}
            </Form>
        </details>
    );
}

type WaiverProps = { url: string; taxes: FolioTaxOption[]; waivers: FolioTaxWaiver[]; canWaive: boolean };

export function TaxWaiversCard({ url, taxes, waivers, canWaive }: WaiverProps) {
    const [reason, setReason] = useState<'paid_elsewhere' | 'guest_receipt'>('paid_elsewhere');
    const waived = waivers.map((w) => w.taxId);
    const open = taxes.filter((tax) => tax.waivable && !waived.includes(tax.id));
    if (waivers.length === 0 && (!canWaive || open.length === 0)) return null;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Taxes paid elsewhere</CardTitle>
                <CardDescription>
                    A waived tax is reversed on posted nights and left off nights not posted yet. Add-ons keep their
                    tax.
                </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-4">
                {waivers.map((w) => (
                    <div key={w.taxId} className="flex flex-wrap items-center justify-between gap-2 text-sm">
                        <span>
                            {w.name} · {w.reason === 'guest_receipt' ? 'Guest receipt' : `Paid to ${w.paidTo}`} ·{' '}
                            {w.reference}
                        </span>
                        {canWaive && (
                            <Form action={w.removeUrl} method="delete" options={{ preserveScroll: true }}>
                                {({ processing }) => (
                                    <Button size="sm" variant="ghost" loading={processing}>
                                        Charge again
                                    </Button>
                                )}
                            </Form>
                        )}
                    </div>
                ))}
                {canWaive && open.length > 0 && (
                    <Form action={url} method="post" className="grid max-w-md gap-3" options={{ preserveScroll: true }}>
                        {({ processing, errors }) => (
                            <>
                                {open.map((tax) => (
                                    <label key={tax.id} className="flex items-center gap-2 text-sm">
                                        <input type="checkbox" name="tax_ids[]" value={tax.id} />
                                        {tax.name}
                                    </label>
                                ))}
                                <label className="grid gap-1.5 text-sm">
                                    Reason
                                    <select
                                        name="reason"
                                        className="h-9 rounded-md border border-input bg-background px-2"
                                        value={reason}
                                        onChange={(e) => setReason(e.target.value as typeof reason)}
                                    >
                                        <option value="paid_elsewhere">Paid to someone else</option>
                                        <option value="guest_receipt">Guest has a receipt</option>
                                    </select>
                                </label>
                                {reason === 'paid_elsewhere' && (
                                    <label className="grid gap-1.5 text-sm">
                                        Paid to
                                        <Input name="paid_to" maxLength={120} required />
                                    </label>
                                )}
                                <label className="grid gap-1.5 text-sm">
                                    Reference
                                    <Input name="reference" maxLength={120} required />
                                </label>
                                <FieldError message={errors.tax_ids ?? errors.paid_to ?? errors.reference} />
                                <Button className="w-fit" loading={processing}>
                                    Waive tax
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
