import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type Price = { age_group_id: number; pricing: string; value: string | null };
type Props = {
    item: { name: string; default_amount: string | null; auto_add: boolean; auto_add_channels: boolean };
    ageGroups: { id: number; label: string }[];
    prices: Price[] | null;
    editUrl: string;
    cataloguesUrl: string;
};

export default function ChargeItemAddOns({ item, ageGroups, prices, editUrl, cataloguesUrl }: Props) {
    const form = useForm({ auto_add: item.auto_add, auto_add_channels: item.auto_add_channels, prices: prices ?? [] });
    const update = (row: Price, changes: Partial<Price>) => {
        form.setData(
            'prices',
            form.data.prices.map((price) =>
                price.age_group_id === row.age_group_id ? { ...price, ...changes } : price,
            ),
        );
    };
    return (
        <AppLayout
            title={item.name}
            actions={
                <Link href={cataloguesUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to catalogues
                </Link>
            }
        >
            <Head title={item.name} />
            <Card className="max-w-xl">
                <CardHeader>
                    <CardTitle>Add-on settings</CardTitle>
                </CardHeader>
                <CardContent>
                    <form
                        className="grid gap-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.transform((data) => ({
                                ...data,
                                auto_add_channels: data.auto_add && data.auto_add_channels,
                            }));
                            form.put(editUrl);
                        }}
                    >
                        <label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                disabled={item.default_amount === null}
                                checked={form.data.auto_add}
                                onChange={(e) => form.setData('auto_add', e.target.checked)}
                            />
                            Add to every new booking
                        </label>
                        {item.default_amount === null && (
                            <p className="text-sm text-muted-foreground">
                                Set a default amount to add this item automatically.
                            </p>
                        )}
                        <label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                disabled={!form.data.auto_add}
                                checked={form.data.auto_add && form.data.auto_add_channels}
                                onChange={(e) => form.setData('auto_add_channels', e.target.checked)}
                            />
                            Also add to channel bookings
                        </label>
                        {form.data.prices.map((row) => (
                            <fieldset className="grid grid-cols-2 gap-2" key={row.age_group_id}>
                                <legend className="mb-1 text-sm font-medium">
                                    {ageGroups.find((group) => group.id === row.age_group_id)?.label}
                                </legend>
                                <select
                                    aria-label="Pricing"
                                    className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                                    value={row.pricing}
                                    onChange={(e) =>
                                        update(row, {
                                            pricing: e.target.value,
                                            value: e.target.value === 'free' ? null : '',
                                        })
                                    }
                                >
                                    <option value="free">Free</option>
                                    <option value="percent" disabled={item.default_amount === null}>
                                        Percent
                                    </option>
                                    <option value="fixed">Fixed amount</option>
                                </select>
                                {row.pricing !== 'free' && (
                                    <Input
                                        aria-label="Value"
                                        type="number"
                                        min={row.pricing === 'percent' ? '0.01' : '0'}
                                        max={row.pricing === 'percent' ? '100' : undefined}
                                        step="0.01"
                                        required
                                        value={row.value ?? ''}
                                        onChange={(e) => update(row, { value: e.target.value })}
                                    />
                                )}
                            </fieldset>
                        ))}
                        {Object.values(form.errors).map((error) => (
                            <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                {error}
                            </p>
                        ))}
                        <Button className="w-fit" loading={form.processing}>
                            Save settings
                        </Button>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
