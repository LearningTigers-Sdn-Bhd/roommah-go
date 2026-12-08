import { Form } from '@inertiajs/react';

import { PortalTable } from '@/components/pms/company-portal/portal-tables';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type Proof = {
    id: number;
    amount: string;
    reference: string | null;
    status: string;
    status_label: string;
    file_name: string;
    reject_reason: string | null;
    created_at: string;
    ar_invoice_id: number | null;
};
export type Bank = {
    id: number;
    bank_name: string;
    account_name: string;
    account_number: string;
    swift_code: string | null;
};

export function ProofList({ proofs, action, currency }: { proofs: Proof[]; action: string; currency: string }) {
    return (
        <PortalTable
            columns={['File', `Amount (${currency})`, 'Reference', 'Status', 'Review note']}
            empty="No payment proofs submitted."
            rows={(proofs ?? []).map((proof) => ({
                key: proof.id,
                cells: [
                    <a href={`${action}/${proof.id}/file`} className="text-primary hover:underline">
                        {proof.file_name}
                    </a>,
                    proof.amount,
                    proof.reference ?? '—',
                    proof.status_label,
                    proof.reject_reason ?? '—',
                ],
            }))}
        />
    );
}

export function ProofForm({ action, banks, currency }: { action: string; banks: Bank[]; currency: string }) {
    const accounts = banks ?? [];
    const choices = accounts.map((bank) => ({
        value: bank.id,
        label: `${bank.bank_name} · ${bank.account_name} · ${bank.account_number}`,
    }));
    return (
        <Form
            action={action}
            method="post"
            options={{ preserveScroll: true }}
            resetOnSuccess
            className="flex flex-col gap-4 rounded-lg border bg-card p-4"
        >
            {({ processing, errors }) => (
                <>
                    <h2 className="font-semibold">Send payment proof</h2>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="flex flex-col gap-1 text-sm">
                            Amount ({currency})<Input name="amount" inputMode="decimal" placeholder="0.00" required />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Bank reference
                            <Input name="reference" maxLength={100} />
                        </label>
                        {choices.length > 0 && (
                            <div className="flex flex-col gap-1 text-sm">
                                <span id="paid-into-label">Paid into</span>
                                <Select
                                    name="bank_account_id"
                                    items={choices}
                                    defaultValue={choices.length === 1 ? choices[0].value : undefined}
                                    required
                                >
                                    <SelectTrigger aria-labelledby="paid-into-label">
                                        <SelectValue placeholder="Choose the account you paid into" />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {choices.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        )}
                        <label className="flex flex-col gap-1 text-sm">
                            File
                            <Input name="file" type="file" accept=".jpg,.jpeg,.png,.webp,.pdf" required />
                            <span className="text-muted-foreground">JPG, PNG, WEBP or PDF up to 10 MB.</span>
                        </label>
                    </div>
                    {Object.values(errors).map((error) => (
                        <p key={error} role="alert" className="text-sm text-destructive">
                            {error}
                        </p>
                    ))}
                    <Button type="submit" loading={processing} className="self-start">
                        Send payment proof
                    </Button>
                </>
            )}
        </Form>
    );
}
