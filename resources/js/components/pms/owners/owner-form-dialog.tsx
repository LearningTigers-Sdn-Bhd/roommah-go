import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

import type { UnitOwnerRow } from './types';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    actionUrl: string;
    method: 'post' | 'put';
    owner: UnitOwnerRow | null;
    kindOptions: EnumOption[];
};

export function OwnerFormDialog({ open, onOpenChange, actionUrl, method, owner, kindOptions }: Props) {
    const [kind, setKind] = useState<'individual' | 'company'>(owner?.kind ?? 'individual');

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPopup className="max-w-xl">
                <DialogHeader>
                    <DialogTitle>{owner ? `Edit ${owner.name}` : 'Add unit owner'}</DialogTitle>
                </DialogHeader>
                <Form
                    action={actionUrl}
                    method={method}
                    onSuccess={() => onOpenChange(false)}
                    className="flex min-h-0 flex-1 flex-col"
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="flex flex-col gap-4">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Owner type</Label>
                                        <Select
                                            name="kind"
                                            items={kindOptions}
                                            value={kind}
                                            onValueChange={(v) =>
                                                setKind((v as 'individual' | 'company') ?? 'individual')
                                            }
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {kindOptions.map((opt) => (
                                                    <SelectItem key={opt.value} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="owner-name">
                                            {kind === 'company' ? 'Company name' : 'Full name'}
                                        </Label>
                                        <Input id="owner-name" name="name" defaultValue={owner?.name ?? ''} required />
                                        {errors.name && (
                                            <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                        )}
                                    </div>
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="owner-email">Email</Label>
                                        <Input
                                            id="owner-email"
                                            name="email"
                                            type="email"
                                            defaultValue={owner?.email ?? ''}
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="owner-phone">Phone (WhatsApp)</Label>
                                        <Input id="owner-phone" name="phone" defaultValue={owner?.phone ?? ''} />
                                    </div>
                                </div>

                                {kind === 'individual' ? (
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-id-num">IC / passport number</Label>
                                            <Input
                                                id="owner-id-num"
                                                name="identity_number"
                                                defaultValue={owner?.identityNumber ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-address">Address</Label>
                                            <Input
                                                id="owner-address"
                                                name="address"
                                                defaultValue={owner?.address ?? ''}
                                            />
                                        </div>
                                    </div>
                                ) : (
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-reg-num">Business registration no.</Label>
                                            <Input
                                                id="owner-reg-num"
                                                name="registration_number"
                                                defaultValue={owner?.registrationNumber ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-pic-name">Person in charge</Label>
                                            <Input
                                                id="owner-pic-name"
                                                name="pic_name"
                                                defaultValue={owner?.picName ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-pic-phone">PIC phone</Label>
                                            <Input
                                                id="owner-pic-phone"
                                                name="pic_phone"
                                                defaultValue={owner?.picPhone ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="owner-pic-email">PIC email</Label>
                                            <Input
                                                id="owner-pic-email"
                                                name="pic_email"
                                                type="email"
                                                defaultValue={owner?.picEmail ?? ''}
                                            />
                                        </div>
                                    </div>
                                )}

                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="owner-login-email">Portal login email</Label>
                                    <Input
                                        id="owner-login-email"
                                        name="login_email"
                                        type="email"
                                        defaultValue={owner?.loginEmail ?? ''}
                                        placeholder="Leave blank to disable portal access"
                                    />
                                    {errors.login_email && (
                                        <p className="text-sm text-destructive-foreground">{errors.login_email}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="owner-notes">Notes</Label>
                                    <Input id="owner-notes" name="notes" defaultValue={owner?.notes ?? ''} />
                                </div>
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" loading={processing}>
                                    {owner ? 'Save owner' : 'Add owner'}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
