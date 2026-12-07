import { Button as BaseButton } from '@base-ui/react/button';
import { useForm } from '@inertiajs/react';

import { TransactionCodeHistory, type CodeVersion } from '@/components/pms/transaction-code-history';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

import type { Discount, DiscountOptions } from './types';

type Props = DiscountOptions & { url: string; discount?: Discount; onClose: () => void; history: CodeVersion[] };

export function DiscountForm({ url, discount, onClose, types, scopes, charges, currency, history }: Props) {
    const form = useForm({
        name: discount?.name ?? '',
        code: discount?.code ?? '',
        type: discount?.type ?? 'percent',
        value: discount?.value ?? '',
        allow_override: discount?.allow_override ?? false,
        scope: discount?.scope ?? 'unit_only',
        active: discount?.active ?? true,
        transaction_code_ids: discount?.transaction_code_ids ?? [],
    });
    const data = form.data;

    function submit(event: React.FormEvent) {
        event.preventDefault();
        form.transform((draft) => ({ ...draft, value: draft.value || null }));
        if (discount) {
            form.put(`${url}/${discount.id}`, { onSuccess: onClose });
        } else {
            form.post(url, { onSuccess: onClose });
        }
    }

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogPopup bottomStickOnMobile={false} className="fixed inset-y-0 end-0 max-h-none rounded-none">
                <DialogHeader>
                    <DialogTitle>{discount ? 'Edit discount' : 'Add discount'}</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
                    <DialogPanel className="flex flex-col gap-4">
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="grid gap-1.5">
                                <Label htmlFor="discount-name">Name</Label>
                                <Input
                                    id="discount-name"
                                    value={data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    required
                                    maxLength={100}
                                />
                            </div>
                            <div className="grid gap-1.5">
                                <Label htmlFor="discount-code">Code</Label>
                                <Input
                                    id="discount-code"
                                    value={data.code}
                                    onChange={(e) => form.setData('code', e.target.value)}
                                    required
                                    maxLength={20}
                                />
                                {discount && <TransactionCodeHistory history={history} />}
                            </div>
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="grid content-start gap-1.5">
                                <Label htmlFor="discount-type">Pricing</Label>
                                <Select
                                    name="type"
                                    items={types}
                                    value={data.type}
                                    onValueChange={(value) => value && form.setData('type', value)}
                                >
                                    <SelectTrigger id="discount-type">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {types.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            {data.type !== 'open' && (
                                <div className="grid gap-1.5">
                                    <Label htmlFor="discount-value">
                                        {data.type === 'percent' ? 'Percentage (%)' : `Amount (${currency})`}
                                    </Label>
                                    <Input
                                        id="discount-value"
                                        inputMode="decimal"
                                        value={data.value}
                                        onChange={(e) => form.setData('value', e.target.value)}
                                        required
                                    />
                                </div>
                            )}
                        </div>
                        {data.type === 'fixed' && (
                            <Label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={data.allow_override}
                                    onChange={(e) => form.setData('allow_override', e.target.checked)}
                                />
                                Allow staff to change the amount
                            </Label>
                        )}
                        <div className="grid gap-1.5">
                            <Label htmlFor="discount-scope">Applies to</Label>
                            <Select
                                name="scope"
                                items={scopes}
                                value={data.scope}
                                onValueChange={(value) => value && form.setData('scope', value)}
                            >
                                <SelectTrigger id="discount-scope">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {scopes.map((item) => (
                                        <SelectItem key={item.value} value={item.value}>
                                            {item.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                        {data.scope === 'selected' && (
                            <fieldset className="grid gap-2">
                                <legend className="mb-2 text-sm font-medium">Charge codes</legend>
                                {charges.map((charge) => (
                                    <Label key={charge.id} className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={data.transaction_code_ids.includes(charge.id)}
                                            onChange={(e) =>
                                                form.setData(
                                                    'transaction_code_ids',
                                                    e.target.checked
                                                        ? [...data.transaction_code_ids, charge.id]
                                                        : data.transaction_code_ids.filter((id) => id !== charge.id),
                                                )
                                            }
                                        />
                                        {charge.name}
                                    </Label>
                                ))}
                            </fieldset>
                        )}
                        <Label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={data.active}
                                onChange={(e) => form.setData('active', e.target.checked)}
                            />
                            Active
                        </Label>
                        {Object.values(form.errors).map((error) => (
                            <p key={error} role="alert" className="text-sm text-destructive-foreground">
                                {error}
                            </p>
                        ))}
                    </DialogPanel>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={onClose}>
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            loading={form.processing}
                            disabled={form.processing}
                            render={<BaseButton focusableWhenDisabled />}
                        >
                            Save discount
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
