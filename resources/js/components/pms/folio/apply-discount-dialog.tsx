import { Form } from '@inertiajs/react';
import { Percent } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { FolioDiscountOption } from '@/types/pms';

type QuoteLine = { folio_line_id: number; description: string; amount: string; share: string };
type Quote = { lines: QuoteLine[]; subtotal: string; amount: string | null; fingerprint: string };

type Props = {
    quoteUrl: string;
    actionUrl: string;
    currency: string;
    discounts: FolioDiscountOption[];
    canSetAmounts: boolean;
};

function readXsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export function ApplyDiscountDialog({ quoteUrl, actionUrl, currency, discounts, canSetAmounts }: Props) {
    const [open, setOpen] = useState(false);
    const [discountId, setDiscountId] = useState('');
    const [amount, setAmount] = useState('');
    const [quote, setQuote] = useState<Quote | null>(null);
    const [refusal, setRefusal] = useState<string | null>(null);
    const selected = discounts.find((d) => String(d.id) === discountId);
    const amountEditable =
        selected && selected.type !== 'percent' && (selected.type === 'open' || selected.allow_override);

    async function review(id: string, entered: string) {
        setQuote(null);
        setRefusal(null);
        if (!id) return;
        const res = await fetch(quoteUrl, {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-Requested-With': 'XMLHttpRequest',
                'X-XSRF-TOKEN': readXsrfToken(),
            },
            body: JSON.stringify({ discount_id: Number(id), amount: entered === '' ? null : entered }),
        });
        const data = (await res.json()) as { quote?: Quote; refusal?: string; error?: string };
        setQuote(data.quote ?? null);
        setRefusal(data.error || data.refusal || null);
    }

    function choose(val: string | null) {
        const id = val ?? '';
        const option = discounts.find((d) => String(d.id) === id);
        const nextAmount = option?.type === 'fixed' && option.value ? option.value : '';
        setDiscountId(id);
        setAmount(nextAmount);
        void review(id, nextAmount);
    }

    const items = discounts.map((d) => ({ value: String(d.id), label: d.name }));

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" />}>
                <Percent className="size-4" />
                Apply discount
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Apply discount</DialogTitle>
                    <DialogDescription>
                        Each eligible charge gets its own discount line, and its percentage taxes go down with it. Flat
                        taxes, such as tourism tax, stay as they are.
                    </DialogDescription>
                </DialogHeader>
                <Form action={actionUrl} method="post" onSuccess={() => setOpen(false)} className="flex flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <div className="flex flex-col gap-1.5">
                                    <Label>Discount</Label>
                                    <Select name="discount_id" items={items} value={discountId} onValueChange={choose}>
                                        <SelectTrigger>
                                            <SelectValue placeholder="Choose a discount" />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {items.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                {amountEditable && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="discount-amount">Amount ({currency})</Label>
                                        <Input
                                            id="discount-amount"
                                            name="amount"
                                            inputMode="decimal"
                                            value={amount}
                                            disabled={!canSetAmounts}
                                            onChange={(e) => setAmount(e.target.value)}
                                            onBlur={() => void review(discountId, amount)}
                                        />
                                        {!canSetAmounts && (
                                            <p className="text-sm text-muted-foreground">
                                                Only staff who can set discount amounts can change this.
                                            </p>
                                        )}
                                    </div>
                                )}
                                {quote && quote.lines.length > 0 && (
                                    <ul className="flex flex-col gap-1 text-sm">
                                        {quote.lines.map((line) => (
                                            <li key={line.folio_line_id} className="flex justify-between gap-4">
                                                <span>{line.description}</span>
                                                <span className="tabular-nums">−{line.share}</span>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                                <input type="hidden" name="fingerprint" value={quote?.fingerprint ?? ''} />
                                {refusal && <p className="text-sm text-destructive-foreground">{refusal}</p>}
                                {errors.discount && (
                                    <p className="text-sm text-destructive-foreground">{errors.discount}</p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    disabled={!quote || quote.lines.length === 0 || refusal !== null}
                                >
                                    Apply discount
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
