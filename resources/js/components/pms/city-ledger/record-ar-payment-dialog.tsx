import { Form } from '@inertiajs/react';
import { CircleAlert } from 'lucide-react';
import { useEffect, useState } from 'react';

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

export type ArPaymentMethod = { id: number; name: string; requires_reference: boolean };

export function RecordArPaymentDialog({
    url,
    currency,
    businessDate,
    methods,
}: {
    url: string;
    currency: string;
    businessDate: string;
    methods: ArPaymentMethod[];
}) {
    const [open, setOpen] = useState(false);
    const [key, setKey] = useState('');
    const [method, setMethod] = useState(String(methods[0]?.id ?? ''));
    const [reference, setReference] = useState('');
    const requiresReference = methods.some((item) => String(item.id) === method && item.requires_reference);
    const warning = useReferenceWarning(url, open && requiresReference ? reference.trim() : '');
    const options = methods.map((item) => ({ value: String(item.id), label: item.name }));

    function changeOpen(next: boolean) {
        if (next) {
            setKey(crypto.randomUUID());
            setReference('');
            setMethod(String(methods[0]?.id ?? ''));
        }
        setOpen(next);
    }

    return (
        <Dialog open={open} onOpenChange={changeOpen}>
            <DialogTrigger render={<Button disabled={options.length === 0} />}>Record payment</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Record payment</DialogTitle>
                    <DialogDescription>Record money received for the company’s city ledger account.</DialogDescription>
                </DialogHeader>
                <Form action={url} method="post" onSuccess={() => setOpen(false)} className="flex min-h-0 flex-col">
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <input type="hidden" name="idempotency_key" value={key} />
                                <div className="grid gap-1.5">
                                    <Label htmlFor="ar-payment-method">Payment method</Label>
                                    <Select
                                        name="payment_method_id"
                                        items={options}
                                        value={method}
                                        onValueChange={(value) => setMethod(value ?? '')}
                                    >
                                        <SelectTrigger id="ar-payment-method">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {options.map((option) => (
                                                <SelectItem key={option.value} value={option.value}>
                                                    {option.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="ar-payment-amount">Amount ({currency})</Label>
                                        <Input id="ar-payment-amount" name="amount" inputMode="decimal" required />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="ar-payment-date">Received on</Label>
                                        <Input
                                            id="ar-payment-date"
                                            name="received_on"
                                            type="date"
                                            defaultValue={businessDate}
                                            max={businessDate}
                                        />
                                    </div>
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="ar-payment-reference">
                                        Reference {requiresReference ? '(required)' : '(optional)'}
                                    </Label>
                                    <Input
                                        id="ar-payment-reference"
                                        name="reference"
                                        value={reference}
                                        onChange={(event) => setReference(event.target.value)}
                                        required={requiresReference}
                                        maxLength={100}
                                    />
                                    {warning && (
                                        <p role="status" className="flex gap-2 rounded-md border p-2 text-sm">
                                            <CircleAlert aria-hidden="true" className="size-4 shrink-0" />
                                            {warning}
                                        </p>
                                    )}
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="ar-payment-notes">Notes (optional)</Label>
                                    <Input id="ar-payment-notes" name="notes" />
                                </div>
                                <Label className="flex items-center gap-2">
                                    <input type="checkbox" name="allocate" value="true" defaultChecked />
                                    Allocate to oldest invoices
                                </Label>
                                {Object.values(errors).map((error) => (
                                    <p key={error} role="alert" className="text-sm text-destructive">
                                        {error}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={processing}>
                                    Record payment
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

function useReferenceWarning(url: string, reference: string) {
    const [match, setMatch] = useState<{ reference: string; warning: string | null } | null>(null);
    useEffect(() => {
        if (!reference) return;
        const controller = new AbortController();
        const timer = window.setTimeout(async () => {
            const token = document.cookie.split('; ').find((cookie) => cookie.startsWith('XSRF-TOKEN='));
            try {
                const response = await fetch(`${url}/reference-check`, {
                    method: 'POST',
                    headers: {
                        Accept: 'application/json',
                        'Content-Type': 'application/json',
                        'X-XSRF-TOKEN': decodeURIComponent(token?.slice(11) ?? ''),
                    },
                    body: JSON.stringify({ reference }),
                    signal: controller.signal,
                });
                const warning = response.ok ? (await response.json()).warning : null;
                if (!controller.signal.aborted) setMatch({ reference, warning });
            } catch {
                if (!controller.signal.aborted) setMatch({ reference, warning: null });
            }
        }, 300);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [url, reference]);
    return match?.reference === reference ? match.warning : null;
}
