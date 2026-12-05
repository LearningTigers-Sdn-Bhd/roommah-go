import { Form } from '@inertiajs/react';
import { Eye } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import type { UnitOwnerRow } from './types';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    owner: UnitOwnerRow;
    updateUrl: string;
    revealUrl: string;
    canManage: boolean;
    canReveal: boolean;
};

function readCookie(name: string): string {
    const match = document.cookie.match(new RegExp(`(?:^|; )${name}=([^;]*)`));
    return match ? decodeURIComponent(match[1]) : '';
}

export function BankAccountDialog({ open, onOpenChange, owner, updateUrl, revealUrl, canManage, canReveal }: Props) {
    const [revealed, setRevealed] = useState<string | null>(null);
    const [revealing, setRevealing] = useState(false);

    const handleReveal = async () => {
        setRevealing(true);
        try {
            const res = await fetch(revealUrl, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': readCookie('XSRF-TOKEN'),
                },
            });
            if (res.ok) {
                const body = (await res.json()) as { account_number?: string };
                if (body.account_number) {
                    setRevealed(body.account_number);
                }
            }
        } finally {
            setRevealing(false);
        }
    };

    return (
        <Dialog
            open={open}
            onOpenChange={(next) => {
                if (!next) setRevealed(null);
                onOpenChange(next);
            }}
        >
            <DialogPopup className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Bank account · {owner.name}</DialogTitle>
                </DialogHeader>
                <Form
                    action={updateUrl}
                    method="put"
                    onSuccess={() => onOpenChange(false)}
                    className="flex min-h-0 flex-1 flex-col"
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                {owner.bank && (
                                    <div className="flex items-center justify-between rounded-lg border bg-muted/40 px-3 py-2 text-sm">
                                        <span className="font-mono tabular-nums">
                                            {revealed ?? owner.bank.accountNumber}
                                        </span>
                                        {canReveal && !revealed && (
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                loading={revealing}
                                                onClick={handleReveal}
                                            >
                                                <Eye className="size-3.5" aria-hidden="true" />
                                                Reveal
                                            </Button>
                                        )}
                                    </div>
                                )}
                                {canManage && (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="bank-name">Bank name</Label>
                                            <Input
                                                id="bank-name"
                                                name="bank_name"
                                                defaultValue={owner.bank?.bankName ?? ''}
                                                required
                                            />
                                            {errors.bank_name && (
                                                <p className="text-sm text-destructive-foreground">
                                                    {errors.bank_name}
                                                </p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="acct-name">Account holder name</Label>
                                            <Input
                                                id="acct-name"
                                                name="account_name"
                                                defaultValue={owner.bank?.accountName ?? ''}
                                                required
                                            />
                                            {errors.account_name && (
                                                <p className="text-sm text-destructive-foreground">
                                                    {errors.account_name}
                                                </p>
                                            )}
                                        </div>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <div className="flex flex-col gap-1.5">
                                                <Label htmlFor="acct-num">Account number</Label>
                                                <Input
                                                    id="acct-num"
                                                    name="account_number"
                                                    defaultValue={revealed ?? ''}
                                                    placeholder="Enter full number"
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
                                                <Label htmlFor="swift-code">SWIFT code (optional)</Label>
                                                <Input
                                                    id="swift-code"
                                                    name="swift_code"
                                                    defaultValue={owner.bank?.swiftCode ?? ''}
                                                    className="font-mono uppercase"
                                                />
                                                {errors.swift_code && (
                                                    <p className="text-sm text-destructive-foreground">
                                                        {errors.swift_code}
                                                    </p>
                                                )}
                                            </div>
                                        </div>
                                    </>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                                    Close
                                </Button>
                                {canManage && (
                                    <Button type="submit" loading={processing}>
                                        Save bank details
                                    </Button>
                                )}
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
