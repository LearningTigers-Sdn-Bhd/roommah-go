import { Menu } from '@base-ui/react/menu';
import { Form } from '@inertiajs/react';
import { Ellipsis } from 'lucide-react';
import { useRef, useState } from 'react';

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
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type OldSystemOptions = {
    invoiceUrl: string;
    creditUrl: string;
    goLive: string;
    latestOldDate: string;
    headroom: string | null;
};

type Props = { options: OldSystemOptions; company: string; currency: string };

export function OldSystemBalanceDialog({ options, company, currency }: Props) {
    const [open, setOpen] = useState(false);
    const trigger = useRef<HTMLButtonElement>(null);

    return (
        <>
            <Menu.Root>
                <Menu.Trigger ref={trigger} render={<Button variant="outline" size="sm" />}>
                    <Ellipsis aria-hidden="true" />
                    More actions
                </Menu.Trigger>
                <Menu.Portal>
                    <Menu.Positioner align="end" sideOffset={4} className="isolate">
                        <Menu.Popup className="rounded-lg border bg-popover p-1 text-sm text-popover-foreground shadow-md">
                            <Menu.Item
                                className="cursor-pointer rounded-md px-3 py-2 outline-none data-highlighted:bg-accent data-highlighted:text-accent-foreground"
                                onClick={() => setOpen(true)}
                            >
                                Add from old system
                            </Menu.Item>
                        </Menu.Popup>
                    </Menu.Positioner>
                </Menu.Portal>
            </Menu.Root>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent finalFocus={trigger}>
                    <DialogHeader>
                        <DialogTitle>Add from old system</DialogTitle>
                        <DialogDescription>Use the original dates before {options.goLive}.</DialogDescription>
                    </DialogHeader>
                    {open && (
                        <BalanceForm
                            options={options}
                            company={company}
                            currency={currency}
                            onSuccess={() => setOpen(false)}
                        />
                    )}
                </DialogContent>
            </Dialog>
        </>
    );
}

function BalanceForm({ options, company, currency, onSuccess }: Props & { onSuccess: () => void }) {
    const [invoice, setInvoice] = useState(true);
    const [amount, setAmount] = useState('');
    const [idempotencyKey, setIdempotencyKey] = useState('');
    const numberName = invoice ? 'number' : 'reference';
    const dateName = invoice ? 'issued_on' : 'received_on';
    const overBy =
        invoice && options.headroom !== null && /^\d+(\.\d{1,2})?$/.test(amount)
            ? Math.round(Number(amount) * 100) - Math.round(Number(options.headroom) * 100)
            : 0;

    function chooseBalanceType(isInvoice: boolean) {
        if (!isInvoice && !idempotencyKey) {
            setIdempotencyKey(crypto.randomUUID());
        }
        if (isInvoice !== invoice) {
            setAmount('');
            setInvoice(isInvoice);
        }
    }

    return (
        <Form action={invoice ? options.invoiceUrl : options.creditUrl} method="post" onSuccess={onSuccess}>
            {({ errors, processing, clearErrors }) => (
                <>
                    <DialogPanel className="flex flex-col gap-4">
                        <div className="flex flex-wrap gap-2" role="group" aria-label="Balance type">
                            <Button
                                type="button"
                                variant={invoice ? 'secondary' : 'outline'}
                                aria-pressed={invoice}
                                disabled={processing}
                                onClick={() => {
                                    clearErrors();
                                    chooseBalanceType(true);
                                }}
                            >
                                Unpaid invoice
                            </Button>
                            <Button
                                type="button"
                                variant={!invoice ? 'secondary' : 'outline'}
                                aria-pressed={!invoice}
                                disabled={processing}
                                onClick={() => {
                                    clearErrors();
                                    chooseBalanceType(false);
                                }}
                            >
                                Credit on account
                            </Button>
                        </div>
                        {!invoice && <input type="hidden" name="idempotency_key" value={idempotencyKey} />}
                        <div className="grid gap-1.5">
                            <Label htmlFor={numberName}>
                                {invoice ? 'Old invoice number' : 'Old receipt reference'}
                            </Label>
                            <Input
                                key={numberName}
                                id={numberName}
                                name={numberName}
                                maxLength={invoice ? 60 : 100}
                                required
                            />
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="grid gap-1.5">
                                <Label htmlFor={dateName}>{invoice ? 'Issued on' : 'Received on'}</Label>
                                <Input
                                    key={dateName}
                                    id={dateName}
                                    name={dateName}
                                    type="date"
                                    max={options.latestOldDate}
                                    required
                                />
                            </div>
                            {invoice && (
                                <div className="grid gap-1.5">
                                    <Label htmlFor="old-system-due">Due on</Label>
                                    <Input id="old-system-due" name="due_on" type="date" required />
                                </div>
                            )}
                        </div>
                        <div className="grid gap-1.5">
                            <Label htmlFor="old-system-amount">
                                {invoice ? 'Amount still owed' : 'Credit amount'} ({currency})
                            </Label>
                            <Input
                                id="old-system-amount"
                                name="amount"
                                inputMode="decimal"
                                value={amount}
                                onChange={(e) => setAmount(e.target.value)}
                                required
                            />
                            <div role="status" className={overBy > 0 ? 'text-sm text-warning' : 'sr-only'}>
                                {overBy > 0 &&
                                    `${company} will be over its credit limit by ${currency} ${(overBy / 100).toFixed(2)}.`}
                            </div>
                        </div>
                        <div className="grid gap-1.5">
                            <Label htmlFor="old-system-reason">Reason</Label>
                            <Input id="old-system-reason" name="reason" required />
                        </div>
                        {Object.entries(errors).map(([field, error]) => (
                            <p key={field} role="alert" className="text-sm text-destructive">
                                {error}
                            </p>
                        ))}
                    </DialogPanel>
                    <DialogFooter>
                        <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                        <Button type="submit" loading={processing}>
                            {invoice ? 'Add invoice' : 'Add credit'}
                        </Button>
                    </DialogFooter>
                </>
            )}
        </Form>
    );
}
