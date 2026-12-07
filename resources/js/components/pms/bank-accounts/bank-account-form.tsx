import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type BankAccount = {
    id: number;
    bank_name: string;
    account_name: string;
    account_number: string;
    swift_code: string | null;
    active: boolean;
};

const fields = [
    { key: 'bank_name', label: 'Bank name', max: 100 },
    { key: 'account_name', label: 'Account holder', max: 150 },
    { key: 'account_number', label: 'Account number', max: 34 },
    { key: 'swift_code', label: 'SWIFT code (optional)', max: 26 },
] as const;

export function BankAccountForm({
    url,
    account,
    onClose,
}: {
    url: string;
    account?: BankAccount;
    onClose: () => void;
}) {
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogPopup bottomStickOnMobile={false} className="fixed inset-y-0 end-0 max-h-none rounded-none">
                <DialogHeader>
                    <DialogTitle>{account ? 'Edit bank account' : 'Add bank account'}</DialogTitle>
                </DialogHeader>
                <Form
                    action={account ? `${url}/${account.id}` : url}
                    method={account ? 'put' : 'post'}
                    onSuccess={onClose}
                    className="flex min-h-0 flex-1 flex-col"
                    transform={(data) => ({ ...data, active: data.active === 'on' })}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                {fields.map(({ key, label, max }) => (
                                    <div key={key} className="grid gap-1.5">
                                        <Label htmlFor={key}>{label}</Label>
                                        <Input
                                            id={key}
                                            name={key}
                                            defaultValue={account?.[key] ?? ''}
                                            maxLength={max}
                                            required={key !== 'swift_code'}
                                        />
                                        {errors[key] && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors[key]}
                                            </p>
                                        )}
                                    </div>
                                ))}
                                <Label className="flex items-center gap-2">
                                    <input type="checkbox" name="active" defaultChecked={account?.active ?? true} />
                                    Available for transfers
                                </Label>
                            </DialogPanel>
                            <DialogFooter>
                                <Button onClick={onClose} variant="outline">
                                    Cancel
                                </Button>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    disabled={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
                                    Save account
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
