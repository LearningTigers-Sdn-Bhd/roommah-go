import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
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

export type ApiAbility = { value: string; label: string };

export function CreateTokenDialog({ base, abilities }: { base: string; abilities: ApiAbility[] }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button />}>Create token</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Create API token</DialogTitle>
                    <DialogDescription>Choose the integration this token can access.</DialogDescription>
                </DialogHeader>
                <Form action={base} method="post" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                <div className="grid gap-2">
                                    <Label htmlFor="api-token-name">Token name</Label>
                                    <Input id="api-token-name" name="name" maxLength={100} required />
                                    {errors.name && (
                                        <p role="alert" className="text-sm text-destructive">
                                            {errors.name}
                                        </p>
                                    )}
                                </div>
                                <div className="grid gap-2">
                                    <Label htmlFor="api-token-ability">Ability</Label>
                                    <Select name="ability" items={abilities} required>
                                        <SelectTrigger id="api-token-ability">
                                            <SelectValue placeholder="Select an ability" />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {abilities.map(({ value, label }) => (
                                                <SelectItem key={value} value={value}>
                                                    {label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    {errors.ability && (
                                        <p role="alert" className="text-sm text-destructive">
                                            {errors.ability}
                                        </p>
                                    )}
                                </div>
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
                                    Create token
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

export function RevokeTokenDialog({ url, name }: { url: string; name: string }) {
    return (
        <Dialog>
            <DialogTrigger render={<Button variant="outline" size="sm" aria-label={`Revoke ${name}`} />}>
                Revoke
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Revoke API token</DialogTitle>
                    <DialogDescription>{name} will stop working immediately.</DialogDescription>
                </DialogHeader>
                <Form action={url} method="delete">
                    {({ processing }) => (
                        <DialogFooter>
                            <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                            <Button
                                type="submit"
                                variant="destructive"
                                loading={processing}
                                render={<BaseButton focusableWhenDisabled />}
                            >
                                Revoke token
                            </Button>
                        </DialogFooter>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
