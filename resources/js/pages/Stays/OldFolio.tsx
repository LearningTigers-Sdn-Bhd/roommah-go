import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type RowKind = 'room' | 'charge' | 'tax' | 'payment';
type OldRow = {
    key: string;
    kind: RowKind;
    service_date: string;
    charge_item_id: number | null;
    tax_id: number | null;
    description: string;
    quantity: number;
    amount: string;
};
type Props = {
    oldFolio: {
        reference: string;
        go_live_date: string;
        legacy_number: string;
        opening_balance: string;
        rows: OldRow[];
        charge_items: { id: number; name: string }[];
        taxes: { id: number; name: string }[];
    };
    saveUrl: string;
    folioUrl: string;
};

const selectClass = 'h-9 rounded-md border border-input bg-background px-2 text-sm';

export default function OldFolio({ oldFolio, saveUrl, folioUrl }: Props) {
    const [legacyNumber, setLegacyNumber] = useState(oldFolio.legacy_number);
    const [rows, setRows] = useState<OldRow[]>(oldFolio.rows);

    const addRow = (kind: RowKind) =>
        setRows((prev) => [
            ...prev,
            {
                key: crypto.randomUUID(),
                kind,
                service_date: '',
                charge_item_id: kind === 'charge' ? (oldFolio.charge_items[0]?.id ?? null) : null,
                tax_id: kind === 'tax' ? (oldFolio.taxes[0]?.id ?? null) : null,
                description: '',
                quantity: 1,
                amount: '',
            },
        ]);

    const updateRow = (index: number, patch: Partial<OldRow>) =>
        setRows((prev) => prev.map((r, i) => (i === index ? { ...r, ...patch } : r)));

    const removeRow = (index: number) => setRows((prev) => prev.filter((_, i) => i !== index));

    return (
        <AppLayout
            title={`Copy old folio · ${oldFolio.reference}`}
            actions={
                <Link href={folioUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to folio
                </Link>
            }
        >
            <Head title={`Copy old folio · ${oldFolio.reference}`} />
            <Card>
                <CardHeader>
                    <CardTitle>Old system lines</CardTitle>
                    <CardDescription>
                        Every line must have a service date before {oldFolio.go_live_date}. Saving here replaces any
                        single-amount opening balance.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={saveUrl}
                        method="put"
                        className="grid gap-4"
                        transform={() => ({ legacy_number: legacyNumber, rows })}
                    >
                        {({ processing, errors }) => (
                            <>
                                <label className="grid max-w-xs gap-1.5 text-sm">
                                    Old folio number
                                    <Input
                                        value={legacyNumber}
                                        onChange={(e) => setLegacyNumber(e.target.value)}
                                        maxLength={40}
                                    />
                                </label>
                                {rows.map((row, index) => (
                                    <div key={row.key} className="grid gap-2 rounded-md border p-3 md:grid-cols-6">
                                        <span className="self-center text-sm font-medium capitalize">{row.kind}</span>
                                        <Input
                                            type="date"
                                            value={row.service_date}
                                            onChange={(e) => updateRow(index, { service_date: e.target.value })}
                                            required
                                        />
                                        {row.kind === 'charge' && (
                                            <select
                                                className={selectClass}
                                                value={row.charge_item_id ?? ''}
                                                onChange={(e) =>
                                                    updateRow(index, { charge_item_id: Number(e.target.value) || null })
                                                }
                                            >
                                                {oldFolio.charge_items.map((item) => (
                                                    <option key={item.id} value={item.id}>
                                                        {item.name}
                                                    </option>
                                                ))}
                                            </select>
                                        )}
                                        {row.kind === 'tax' && (
                                            <select
                                                className={selectClass}
                                                value={row.tax_id ?? ''}
                                                onChange={(e) =>
                                                    updateRow(index, { tax_id: Number(e.target.value) || null })
                                                }
                                            >
                                                {oldFolio.taxes.map((tax) => (
                                                    <option key={tax.id} value={tax.id}>
                                                        {tax.name}
                                                    </option>
                                                ))}
                                            </select>
                                        )}
                                        <Input
                                            placeholder={row.kind === 'payment' ? 'Receipt ref' : 'Description'}
                                            value={row.description}
                                            onChange={(e) => updateRow(index, { description: e.target.value })}
                                        />
                                        <Input
                                            type="number"
                                            min="0.01"
                                            step="0.01"
                                            placeholder="Amount"
                                            value={row.amount}
                                            onChange={(e) => updateRow(index, { amount: e.target.value })}
                                            required
                                        />
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => removeRow(index)}
                                        >
                                            Remove
                                        </Button>
                                    </div>
                                ))}
                                <div className="flex flex-wrap gap-2">
                                    <Button type="button" size="sm" variant="outline" onClick={() => addRow('room')}>
                                        Add room night
                                    </Button>
                                    <Button type="button" size="sm" variant="outline" onClick={() => addRow('charge')}>
                                        Add charge
                                    </Button>
                                    <Button type="button" size="sm" variant="outline" onClick={() => addRow('tax')}>
                                        Add tax
                                    </Button>
                                    <Button type="button" size="sm" variant="outline" onClick={() => addRow('payment')}>
                                        Add payment
                                    </Button>
                                </div>
                                {Object.values(errors).map((error) => (
                                    <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                        {error}
                                    </p>
                                ))}
                                <Button className="w-fit" loading={processing}>
                                    Save old folio
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
