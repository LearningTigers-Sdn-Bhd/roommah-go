import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

export type AddOnOption = {
    id: number;
    name: string;
    charging_unit: string;
    default_amount: string | null;
    allow_override: boolean;
    auto_add: boolean;
};

type Row = {
    id: number;
    name: string;
    quantity: number;
    unit_amount: string;
    service_date: string | null;
    posted: boolean;
};

export function StayAddOns({ rows, options, url }: { rows: Row[]; options: AddOnOption[]; url?: string }) {
    const [chosen, setChosen] = useState('');
    const item = options.find((option) => String(option.id) === chosen);
    const nightly = item?.charging_unit === 'per_night' || item?.charging_unit === 'per_guest_night';
    return (
        <Card>
            <CardHeader>
                <CardTitle>Add-ons</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4">
                {rows.length === 0 && <p className="text-sm text-muted-foreground">No add-ons</p>}
                {rows.map((row) => (
                    <div
                        key={row.id}
                        className="flex flex-wrap items-center justify-between gap-2 border-b pb-2 text-sm"
                    >
                        <div>
                            <p className="font-medium">{row.name}</p>
                            <p className="text-muted-foreground">
                                {row.quantity} × {row.unit_amount} · {row.service_date ?? 'At check-in'}
                                {row.posted ? ' · Posted' : ''}
                            </p>
                        </div>
                        {url && !row.posted && (
                            <Form action={`${url}/${row.id}`} method="delete" options={{ preserveScroll: true }}>
                                {({ errors, processing }) => (
                                    <>
                                        <Button
                                            loading={processing}
                                            variant="outline"
                                            size="sm"
                                            aria-label={`Remove ${row.name}`}
                                        >
                                            Remove
                                        </Button>
                                        {errors.add_ons && (
                                            <p role="alert" className="text-destructive-foreground">
                                                {errors.add_ons}
                                            </p>
                                        )}
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                ))}
                {url && options.length > 0 && (
                    <Form
                        action={url}
                        method="post"
                        options={{ preserveScroll: true }}
                        className="grid max-w-xl gap-3 sm:grid-cols-2"
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className="grid gap-1.5 text-sm">
                                    Charge item
                                    <select
                                        name="charge_item_id"
                                        required
                                        value={chosen}
                                        onChange={(e) => setChosen(e.target.value)}
                                        className="h-9 rounded-md border border-input bg-background px-2"
                                    >
                                        <option value="">Select an add-on</option>
                                        {options.map((option) => (
                                            <option key={option.id} value={option.id}>
                                                {option.name}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                {item?.charging_unit === 'per_item' && (
                                    <label className="grid gap-1.5 text-sm">
                                        Quantity
                                        <Input name="quantity" type="number" min="1" max="999" defaultValue="1" />
                                    </label>
                                )}
                                {item && (item.allow_override || item.default_amount === null) && (
                                    <label className="grid gap-1.5 text-sm">
                                        Unit amount
                                        <Input
                                            key={item.id}
                                            name="unit_amount"
                                            type="number"
                                            min="0"
                                            step="0.01"
                                            required={item.default_amount === null}
                                            placeholder={item.default_amount ?? undefined}
                                        />
                                    </label>
                                )}
                                {item && !nightly && (
                                    <label className="grid gap-1.5 text-sm">
                                        Service date (optional)
                                        <Input name="service_date" type="date" />
                                    </label>
                                )}
                                {errors.add_ons && (
                                    <p role="alert" className="text-sm text-destructive-foreground sm:col-span-2">
                                        {errors.add_ons}
                                    </p>
                                )}
                                <Button className="w-fit sm:col-span-2" disabled={!item} loading={processing}>
                                    Add extra
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
