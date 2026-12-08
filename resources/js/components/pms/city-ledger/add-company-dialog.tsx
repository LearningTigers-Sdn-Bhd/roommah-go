import { router } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { useState, type FormEvent } from 'react';

import { CompanyPortalCredential, type PortalCredential } from '@/components/pms/city-ledger/company-portal-credential';
import { JsonRequestError, jsonRequest } from '@/lib/json-request';

import { PaymentModeCards } from '@/components/pms/city-ledger/payment-mode-cards';
import type { EnumOption } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';

export function AddCompanyDialog({
    storeUrl,
    types,
    markets,
    currency,
}: {
    storeUrl: string;
    types: EnumOption[];
    markets: EnumOption[];
    currency: string;
}) {
    const [open, setOpen] = useState(false);
    const [type, setType] = useState(types[0]?.value ?? 'corporate');
    const [market, setMarket] = useState('');
    const [directBill, setDirectBill] = useState(true);
    const [paysCollectedTaxes, setPaysCollectedTaxes] = useState(false);
    const marketItems = [{ value: '', label: 'Not set' }, ...markets];

    const [processing, setProcessing] = useState(false);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [handoff, setHandoff] = useState<{ credential: PortalCredential; url: string } | null>(null);

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const data = Object.fromEntries(new FormData(event.currentTarget));
        setProcessing(true);
        setErrors({});
        try {
            const result = await jsonRequest<{ credential?: PortalCredential; url: string }>(
                storeUrl,
                'POST',
                {
                    ...data,
                    type,
                    market: market || null,
                    direct_bill_enabled: directBill,
                    pays_collected_taxes: paysCollectedTaxes,
                    payment_terms_days: data.payment_terms_days ? Number(data.payment_terms_days) : null,
                    portal_cancel_cutoff_days: data.portal_cancel_cutoff_days
                        ? Number(data.portal_cancel_cutoff_days)
                        : null,
                },
                { 'X-Roommah-Credential-Handoff': '1' },
            );
            setOpen(false);
            if (result.credential) setHandoff({ credential: result.credential, url: result.url });
            else router.visit(result.url);
        } catch (error) {
            setErrors(
                error instanceof JsonRequestError
                    ? { general: error.message, ...error.fields }
                    : { general: 'The company could not be added.' },
            );
        } finally {
            setProcessing(false);
        }
    }

    return (
        <>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogTrigger render={<Button />}>
                    <Plus className="size-4" aria-hidden="true" />
                    Add company
                </DialogTrigger>
                <DialogPopup className="max-w-xl">
                    <DialogHeader>
                        <DialogTitle>Add company</DialogTitle>
                    </DialogHeader>
                    <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
                        <DialogPanel className="grid gap-4">
                            <div className="grid gap-3">
                                <Field id="add-company-name" label="Company name" error={errors.name}>
                                    <Input id="add-company-name" name="name" maxLength={200} required />
                                </Field>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Field id="add-company-type" label="Type" error={errors.type}>
                                        <Select
                                            name="type"
                                            items={types}
                                            value={type}
                                            onValueChange={(value) => value && setType(value)}
                                        >
                                            <SelectTrigger id="add-company-type">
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
                                    </Field>
                                    <Field id="add-company-market" label="Market" error={errors.market}>
                                        <Select
                                            name="market"
                                            items={marketItems}
                                            value={market}
                                            onValueChange={(value) => setMarket(value ?? '')}
                                        >
                                            <SelectTrigger id="add-company-market">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {marketItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </Field>
                                </div>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Field id="add-company-email" label="Contact email" error={errors.contact_email}>
                                        <Input id="add-company-email" name="contact_email" type="email" />
                                    </Field>
                                    <Field id="add-company-phone" label="Contact phone" error={errors.contact_phone}>
                                        <Input id="add-company-phone" name="contact_phone" type="tel" />
                                    </Field>
                                </div>
                            </div>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <Field
                                    id="add-company-portal-email"
                                    label="Portal login email"
                                    error={errors.portal_email}
                                >
                                    <Input id="add-company-portal-email" name="portal_email" type="email" />
                                </Field>
                                <Field
                                    id="add-company-portal-cutoff"
                                    label="Free cancellation days before arrival"
                                    error={errors.portal_cancel_cutoff_days}
                                >
                                    <Input
                                        id="add-company-portal-cutoff"
                                        name="portal_cancel_cutoff_days"
                                        type="number"
                                        min={0}
                                    />
                                </Field>
                            </div>
                            <Separator />
                            <PaymentModeCards
                                directBill={directBill}
                                onDirectBillChange={setDirectBill}
                                paysCollectedTaxes={paysCollectedTaxes}
                                onPaysCollectedTaxesChange={setPaysCollectedTaxes}
                            />
                            {directBill && (
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Field
                                        id="add-company-limit"
                                        label={`Credit limit (${currency})`}
                                        error={errors.credit_limit}
                                    >
                                        <Input
                                            id="add-company-limit"
                                            name="credit_limit"
                                            inputMode="decimal"
                                            placeholder="No limit"
                                        />
                                    </Field>
                                    <Field
                                        id="add-company-terms"
                                        label="Payment terms (days)"
                                        error={errors.payment_terms_days}
                                    >
                                        <Input
                                            id="add-company-terms"
                                            name="payment_terms_days"
                                            type="number"
                                            min={0}
                                            max={365}
                                            placeholder="30"
                                        />
                                    </Field>
                                </div>
                            )}
                        </DialogPanel>
                        {errors.general && Object.keys(errors).length === 1 && (
                            <p role="alert" className="px-4 text-sm text-destructive">
                                {errors.general}
                            </p>
                        )}
                        <DialogFooter>
                            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
                            <Button type="submit" loading={processing}>
                                Add company
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogPopup>
            </Dialog>
            {handoff && (
                <CompanyPortalCredential
                    credential={handoff.credential}
                    onClose={() => {
                        const url = handoff.url;
                        setHandoff(null);
                        router.visit(url);
                    }}
                />
            )}
        </>
    );
}

function Field({
    id,
    label,
    error,
    children,
}: {
    id: string;
    label: string;
    error?: string;
    children: React.ReactNode;
}) {
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={id}>{label}</Label>
            {children}
            {error && (
                <p role="alert" className="text-xs text-destructive-foreground">
                    {error}
                </p>
            )}
        </div>
    );
}
