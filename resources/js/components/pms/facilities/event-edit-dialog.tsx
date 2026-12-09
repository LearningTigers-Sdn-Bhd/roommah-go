import { useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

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

type Option = { id: number; name: string };

type Props = {
    updateUrl: string;
    event: {
        name: string;
        starts_on: string;
        ends_on: string;
        payer_guest_id: number | null;
        payer_company_id: number | null;
        notes: string | null;
    };
    guests: Option[];
    companies: Option[];
    canCompany: boolean;
};

export function EventEditDialog({ updateUrl, event, guests, companies, canCompany }: Props) {
    const [open, setOpen] = useState(false);
    const [payerKind, setPayerKind] = useState<'guest' | 'company'>(event.payer_company_id ? 'company' : 'guest');
    const form = useForm({
        name: event.name,
        starts_on: event.starts_on,
        ends_on: event.ends_on,
        payer_guest_id: event.payer_guest_id ? String(event.payer_guest_id) : guests[0] ? String(guests[0].id) : '',
        payer_company_id: event.payer_company_id
            ? String(event.payer_company_id)
            : companies[0]
              ? String(companies[0].id)
              : '',
        notes: event.notes ?? '',
    });

    const guestItems = guests.map((g) => ({ value: String(g.id), label: g.name }));
    const companyItems = companies.map((c) => ({ value: String(c.id), label: c.name }));
    const errors = form.errors as Record<string, string | undefined>;

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            name: d.name,
            starts_on: d.starts_on,
            ends_on: d.ends_on,
            payer_guest_id: payerKind === 'guest' && d.payer_guest_id ? Number(d.payer_guest_id) : null,
            payer_company_id: payerKind === 'company' && d.payer_company_id ? Number(d.payer_company_id) : null,
            notes: d.notes || null,
        }));
        form.put(updateUrl, { preserveScroll: true, onSuccess: () => setOpen(false) });
    }

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" variant="outline" />}>Edit event</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Edit event</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex flex-col">
                    <DialogPanel className="flex flex-col gap-3">
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="edit-ev-name">Event name</Label>
                            <Input
                                id="edit-ev-name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                required
                            />
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="edit-ev-start">Starts on</Label>
                                <Input
                                    id="edit-ev-start"
                                    type="date"
                                    value={form.data.starts_on}
                                    onChange={(e) => form.setData('starts_on', e.target.value)}
                                    required
                                />
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="edit-ev-end">Ends on</Label>
                                <Input
                                    id="edit-ev-end"
                                    type="date"
                                    value={form.data.ends_on}
                                    onChange={(e) => form.setData('ends_on', e.target.value)}
                                    required
                                />
                            </div>
                        </div>
                        <div className="flex flex-col gap-2">
                            <div className="flex gap-2">
                                <Button
                                    type="button"
                                    size="sm"
                                    variant={payerKind === 'guest' ? 'secondary' : 'outline'}
                                    onClick={() => setPayerKind('guest')}
                                >
                                    Guest
                                </Button>
                                {canCompany && companyItems.length > 0 && (
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant={payerKind === 'company' ? 'secondary' : 'outline'}
                                        onClick={() => setPayerKind('company')}
                                    >
                                        Company
                                    </Button>
                                )}
                            </div>
                            {payerKind === 'guest' ? (
                                <Select
                                    name="payer_guest_id"
                                    items={guestItems}
                                    value={form.data.payer_guest_id}
                                    onValueChange={(v) => v && form.setData('payer_guest_id', v)}
                                >
                                    <SelectTrigger aria-label="Guest payer">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {guestItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            ) : (
                                <Select
                                    name="payer_company_id"
                                    items={companyItems}
                                    value={form.data.payer_company_id}
                                    onValueChange={(v) => v && form.setData('payer_company_id', v)}
                                >
                                    <SelectTrigger aria-label="Company payer">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {companyItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            )}
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="edit-ev-notes">Notes</Label>
                            <Input
                                id="edit-ev-notes"
                                value={form.data.notes}
                                onChange={(e) => form.setData('notes', e.target.value)}
                            />
                        </div>
                        {errors.facility && (
                            <p role="alert" className="text-xs text-destructive">
                                {errors.facility}
                            </p>
                        )}
                    </DialogPanel>
                    <DialogFooter>
                        <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                        <Button type="submit" loading={form.processing}>
                            Save event
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
