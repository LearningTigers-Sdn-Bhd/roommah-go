import { Form, Head } from '@inertiajs/react';

import type { BankHistoryEntry, MaskedBankAccount } from '@/components/pms/owners/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { OwnerLayout } from '@/layouts/owner-layout';

type Props = {
    bank: MaskedBankAccount | null;
    history: BankHistoryEntry[];
    updateUrl: string;
};

export default function OwnerBank({ bank, history, updateUrl }: Props) {
    return (
        <OwnerLayout title="Bank details">
            <Head title="Bank details · Owner portal" />

            <Card className="max-w-xl">
                <CardHeader>
                    <CardTitle>Payout bank account</CardTitle>
                    <CardDescription>
                        Where your operator sends monthly statement payouts. Every change is logged.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={updateUrl} method="put" className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="owner-bank-name">Bank name</Label>
                                    <Input
                                        id="owner-bank-name"
                                        name="bank_name"
                                        defaultValue={bank?.bankName ?? ''}
                                        required
                                    />
                                    {errors.bank_name && (
                                        <p className="text-sm text-destructive-foreground">{errors.bank_name}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="owner-acct-name">Account holder name</Label>
                                    <Input
                                        id="owner-acct-name"
                                        name="account_name"
                                        defaultValue={bank?.accountName ?? ''}
                                        required
                                    />
                                    {errors.account_name && (
                                        <p className="text-sm text-destructive-foreground">{errors.account_name}</p>
                                    )}
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="owner-acct-num">Account number</Label>
                                        <Input
                                            id="owner-acct-num"
                                            name="account_number"
                                            defaultValue={bank?.accountNumber ?? ''}
                                            className="font-mono tabular-nums"
                                            required
                                        />
                                        {errors.account_number && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.account_number}
                                            </p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="owner-swift">SWIFT code (optional)</Label>
                                        <Input
                                            id="owner-swift"
                                            name="swift_code"
                                            defaultValue={bank?.swiftCode ?? ''}
                                            className="font-mono uppercase"
                                        />
                                        {errors.swift_code && (
                                            <p className="text-sm text-destructive-foreground">{errors.swift_code}</p>
                                        )}
                                    </div>
                                </div>
                                <div className="flex justify-end">
                                    <Button type="submit" loading={processing}>
                                        Save bank details
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>

            {history.length > 0 && (
                <Card className="max-w-xl">
                    <CardHeader>
                        <CardTitle>Recent changes</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3 text-sm">
                        {history.map((entry, idx) => (
                            <div key={idx} className="rounded-lg border px-4 py-2.5">
                                <p className="text-xs text-muted-foreground tabular-nums">
                                    Updated by {entry.by} · {entry.changedAt}
                                </p>
                                <ul className="mt-1 flex flex-col gap-0.5">
                                    {entry.changes.map((c, j) => (
                                        <li key={j}>
                                            {c.field}: {c.from ?? '—'} → {c.to ?? '—'}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ))}
                    </CardContent>
                </Card>
            )}
        </OwnerLayout>
    );
}
