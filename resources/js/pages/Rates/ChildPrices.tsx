import { Button as BaseButton } from '@base-ui/react/button';
import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Price = { age_group_id: number; pricing: string; value: string | null };
type Props = {
    plan: { name: string; needs_child_price_review: boolean };
    groups: { id: number; label: string; min_age: number; max_age: number }[];
    prices: Price[];
    pricingOptions: { value: string; label: string }[];
    currency: string;
    url: string;
    listUrl: string;
};

export default function ChildPrices({ plan, groups, prices, pricingOptions, currency, url, listUrl }: Props) {
    const form = useForm({
        prices: groups.map(
            (group, i) =>
                prices.find((price) => price.age_group_id === group.id) ?? {
                    age_group_id: group.id,
                    pricing: i === 0 ? 'free' : 'percent',
                    value: i === 0 ? null : '50.00',
                },
        ),
    });

    function update(id: number, patch: Partial<Price>) {
        form.setData(
            'prices',
            form.data.prices.map((price) => (price.age_group_id === id ? { ...price, ...patch } : price)),
        );
    }

    return (
        <AppLayout
            title={`${plan.name} child prices`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} child prices`} />
            <form
                className="grid max-w-2xl gap-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.transform((data) => ({
                        prices: data.prices.map((price) => ({
                            ...price,
                            value: price.pricing === 'free' ? null : price.value,
                        })),
                    }));
                    form.put(url);
                }}
            >
                {plan.needs_child_price_review && (
                    <p className="text-sm text-muted-foreground">Age groups changed. Review each price and save.</p>
                )}
                {groups.length === 0 && (
                    <p className="text-sm text-muted-foreground">This property has no child age groups.</p>
                )}
                {groups.map((group, i) => {
                    const price = form.data.prices[i];
                    return (
                        <fieldset key={group.id} className="grid gap-3 rounded-md border p-3 sm:grid-cols-2">
                            <legend className="px-1 text-sm font-medium">
                                {group.label} ({group.min_age}–{group.max_age})
                            </legend>
                            <div className="grid gap-1.5">
                                <Label htmlFor={`pricing-${group.id}`}>Pricing</Label>
                                <Select
                                    name={`pricing-${group.id}`}
                                    value={price.pricing}
                                    items={pricingOptions}
                                    onValueChange={(value) => value && update(group.id, { pricing: value })}
                                >
                                    <SelectTrigger id={`pricing-${group.id}`}>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {pricingOptions.map((option) => (
                                            <SelectItem value={option.value} key={option.value}>
                                                {option.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            {price.pricing !== 'free' && (
                                <div className="grid gap-1.5">
                                    <Label htmlFor={`age-price-${group.id}`}>
                                        {price.pricing === 'fixed' ? `Amount (${currency})` : 'Percentage (%)'}
                                    </Label>
                                    <Input
                                        id={`age-price-${group.id}`}
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        max={price.pricing === 'percent' ? 100 : undefined}
                                        value={price.value ?? ''}
                                        onChange={(event) => update(group.id, { value: event.target.value })}
                                        required
                                    />
                                </div>
                            )}
                        </fieldset>
                    );
                })}
                {Object.entries(form.errors).map(([field, message]) => (
                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                        {message}
                    </p>
                ))}
                <div>
                    <Button
                        type="submit"
                        loading={form.processing}
                        disabled={form.processing}
                        render={<BaseButton focusableWhenDisabled />}
                    >
                        Save child prices
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
