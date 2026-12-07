import { Button as BaseButton } from '@base-ui/react/button';
import { Form, Head, useForm } from '@inertiajs/react';
import { ArrowDownIcon, ArrowUpIcon } from 'lucide-react';
import { useState } from 'react';

import { BankAccountForm, type BankAccount } from '@/components/pms/bank-accounts/bank-account-form';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = { accounts: BankAccount[]; url: string; orderUrl: string };

export default function BankAccounts({ accounts, url, orderUrl }: Props) {
    const [editing, setEditing] = useState<BankAccount | 'new' | null>(null);
    const [archiving, setArchiving] = useState<BankAccount | null>(null);
    const orderForm = useForm({ order: [] as number[] });
    const availability = useForm({} as Omit<BankAccount, 'id'>);
    const available = accounts.filter((account) => account.active);

    function move(index: number, offset: number) {
        const order = available.map((account) => account.id);
        const destination = index + offset;
        [order[index], order[destination]] = [order[destination], order[index]];
        orderForm.transform(() => ({ order }));
        orderForm.put(orderUrl, { preserveScroll: true });
    }

    function toggle({ id, ...fields }: BankAccount) {
        availability.transform(() => ({ ...fields, active: !fields.active }));
        availability.put(`${url}/${id}`, { preserveScroll: true });
    }

    return (
        <AppLayout title="Bank accounts">
            <Head title="Bank accounts" />
            <div className="grid gap-4">
                <div>
                    <Button onClick={() => setEditing('new')}>Add bank account</Button>
                </div>
                {orderForm.errors.order && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {orderForm.errors.order}
                    </p>
                )}
                {Object.values(availability.errors).map((error) => (
                    <p key={error} role="alert" className="text-sm text-destructive-foreground">
                        {error}
                    </p>
                ))}
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Available</TableHead>
                            <TableHead>Bank</TableHead>
                            <TableHead>Account holder</TableHead>
                            <TableHead>Account number</TableHead>
                            <TableHead>SWIFT</TableHead>
                            <TableHead className="text-right">Actions</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {accounts.map((account, index) => (
                            <TableRow key={account.id}>
                                <TableCell>
                                    <input
                                        type="checkbox"
                                        aria-label={`Available ${account.bank_name} ${account.account_number}`}
                                        checked={account.active}
                                        disabled={availability.processing}
                                        onChange={() => toggle(account)}
                                    />
                                </TableCell>
                                <TableCell className="font-medium">{account.bank_name}</TableCell>
                                <TableCell>{account.account_name}</TableCell>
                                <TableCell className="tabular-nums">{account.account_number}</TableCell>
                                <TableCell className="font-mono">{account.swift_code ?? '—'}</TableCell>
                                <TableCell>
                                    <div className="flex justify-end gap-1">
                                        {account.active && (
                                            <>
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Move ${account.bank_name} up`}
                                                    disabled={index === 0 || orderForm.processing}
                                                    onClick={() => move(index, -1)}
                                                >
                                                    <ArrowUpIcon />
                                                </Button>
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Move ${account.bank_name} down`}
                                                    disabled={index === available.length - 1 || orderForm.processing}
                                                    onClick={() => move(index, 1)}
                                                >
                                                    <ArrowDownIcon />
                                                </Button>
                                            </>
                                        )}
                                        <Button size="sm" variant="ghost" onClick={() => setEditing(account)}>
                                            Edit
                                        </Button>
                                        <Button size="sm" variant="ghost" onClick={() => setArchiving(account)}>
                                            Archive
                                        </Button>
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))}
                        {!accounts.length && (
                            <TableRow>
                                <TableCell colSpan={6}>No bank accounts yet.</TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </div>
            {editing && (
                <BankAccountForm
                    url={url}
                    account={editing === 'new' ? undefined : editing}
                    onClose={() => setEditing(null)}
                />
            )}
            {archiving && (
                <Dialog open onOpenChange={(open) => !open && setArchiving(null)}>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>Archive {archiving.bank_name}?</DialogTitle>
                            <DialogDescription>
                                The account will no longer appear in the property’s payment instructions.
                            </DialogDescription>
                        </DialogHeader>
                        <Form action={`${url}/${archiving.id}`} method="delete" onSuccess={() => setArchiving(null)}>
                            {({ processing, errors }) => (
                                <>
                                    {Object.values(errors).map((error) => (
                                        <p
                                            key={error}
                                            role="alert"
                                            className="px-6 text-sm text-destructive-foreground"
                                        >
                                            {error}
                                        </p>
                                    ))}
                                    <DialogFooter>
                                        <Button variant="outline" onClick={() => setArchiving(null)}>
                                            Cancel
                                        </Button>
                                        <Button
                                            type="submit"
                                            variant="destructive"
                                            loading={processing}
                                            disabled={processing}
                                            render={<BaseButton focusableWhenDisabled />}
                                        >
                                            Archive account
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogPopup>
                </Dialog>
            )}
        </AppLayout>
    );
}
