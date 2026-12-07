import { Head, useForm } from '@inertiajs/react';
import { ArrowDownIcon, ArrowUpIcon } from 'lucide-react';
import { useState } from 'react';

import { DiscountForm } from '@/components/pms/discounts/discount-form';
import type { Discount, DiscountOptions } from '@/components/pms/discounts/types';
import type { CatalogueHistory } from '@/components/pms/transaction-code-history';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = DiscountOptions & { discounts: Discount[]; url: string; orderUrl: string; codeHistory: CatalogueHistory };

export default function Discounts({ discounts, url, orderUrl, codeHistory, ...options }: Props) {
    const [editing, setEditing] = useState<Discount | 'new' | null>(null);
    const orderForm = useForm({ order: [] as number[] });
    const active = discounts.filter((discount) => discount.active);

    function move(index: number, direction: number) {
        const order = active.map((discount) => discount.id);
        const destination = index + direction;
        [order[index], order[destination]] = [order[destination], order[index]];
        orderForm.transform(() => ({ order }));
        orderForm.put(orderUrl, { preserveScroll: true });
    }

    return (
        <AppLayout title="Discounts">
            <Head title="Discounts" />
            <div className="grid gap-4">
                <div>
                    <Button onClick={() => setEditing('new')}>Add discount</Button>
                </div>
                {orderForm.errors.order && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {orderForm.errors.order}
                    </p>
                )}
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Name</TableHead>
                            <TableHead>Code</TableHead>
                            <TableHead>Pricing</TableHead>
                            <TableHead>Applies to</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead className="text-right">Actions</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {discounts.map((discount, index) => (
                            <TableRow key={discount.id}>
                                <TableCell className="font-medium">{discount.name}</TableCell>
                                <TableCell className="font-mono">{discount.code}</TableCell>
                                <TableCell className="tabular-nums">
                                    {pricingLabel(discount, options.currency)}
                                </TableCell>
                                <TableCell>
                                    {discount.scope === 'selected'
                                        ? options.charges
                                              .filter((charge) => discount.transaction_code_ids.includes(charge.id))
                                              .map((charge) => charge.name)
                                              .join(', ')
                                        : options.scopes.find((scope) => scope.value === discount.scope)?.label}
                                </TableCell>
                                <TableCell>
                                    <Badge variant={discount.active ? 'success' : 'secondary'}>
                                        {discount.active ? 'Active' : 'Inactive'}
                                    </Badge>
                                </TableCell>
                                <TableCell>
                                    <div className="flex justify-end gap-1">
                                        {discount.active && (
                                            <>
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Move ${discount.name} up`}
                                                    disabled={index === 0 || orderForm.processing}
                                                    onClick={() => move(index, -1)}
                                                >
                                                    <ArrowUpIcon />
                                                </Button>
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Move ${discount.name} down`}
                                                    disabled={index === active.length - 1 || orderForm.processing}
                                                    onClick={() => move(index, 1)}
                                                >
                                                    <ArrowDownIcon />
                                                </Button>
                                            </>
                                        )}
                                        <Button
                                            size="sm"
                                            variant="ghost"
                                            onClick={() => setEditing(discount)}
                                            aria-label={`Edit ${discount.name}`}
                                        >
                                            Edit
                                        </Button>
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))}
                        {!discounts.length && (
                            <TableRow>
                                <TableCell colSpan={6}>No discounts yet.</TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </div>
            {editing && (
                <DiscountForm
                    {...options}
                    url={url}
                    discount={editing === 'new' ? undefined : editing}
                    history={editing === 'new' ? [] : (codeHistory[editing.posting_code_id] ?? [])}
                    onClose={() => setEditing(null)}
                />
            )}
        </AppLayout>
    );
}

function pricingLabel(discount: Discount, currency: string) {
    if (discount.type === 'percent') return `${discount.value}%`;
    if (discount.type === 'fixed') return `${currency} ${discount.value}`;
    return 'Enter when used';
}
