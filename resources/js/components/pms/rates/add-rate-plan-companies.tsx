import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function AddRatePlanCompanies({ companies, url }: { companies: { id: number; name: string }[]; url: string }) {
    const [open, setOpen] = useState(false);
    const [search, setSearch] = useState('');
    const [selected, setSelected] = useState<number[]>([]);
    const visible = companies.filter((company) => company.name.toLowerCase().includes(search.trim().toLowerCase()));
    const changeOpen = (next: boolean) => {
        setOpen(next);
        if (!next) {
            setSearch('');
            setSelected([]);
        }
    };

    return (
        <Dialog open={open} onOpenChange={changeOpen}>
            <DialogTrigger render={<Button variant="outline" size="sm" disabled={!companies.length} />}>
                Add companies
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Add companies</DialogTitle>
                    <DialogDescription>
                        Selected companies get access at the front desk and in the portal.
                    </DialogDescription>
                </DialogHeader>
                <Form
                    action={url}
                    method="post"
                    className="grid gap-3"
                    transform={() => ({ company_ids: selected })}
                    onSuccess={() => changeOpen(false)}
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <>
                            <Input
                                aria-label="Search companies"
                                placeholder="Search companies"
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                            />
                            <div className="grid max-h-60 gap-3 overflow-y-auto p-1">
                                {visible.map((company) => (
                                    <Label key={company.id} className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={selected.includes(company.id)}
                                            onChange={(event) => {
                                                const checked = event.target.checked;
                                                setSelected((ids) =>
                                                    checked
                                                        ? [...ids, company.id]
                                                        : ids.filter((id) => id !== company.id),
                                                );
                                            }}
                                        />
                                        {company.name}
                                    </Label>
                                ))}
                                {!visible.length && (
                                    <p className="text-sm text-muted-foreground">No matching companies.</p>
                                )}
                            </div>
                            {Object.entries(errors).map(([field, message]) => (
                                <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                    {message}
                                </p>
                            ))}
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
                                <Button
                                    type="submit"
                                    disabled={!selected.length}
                                    loading={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
                                    Add companies
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
