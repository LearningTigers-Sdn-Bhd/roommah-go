import { Head, Link, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Option = { id: number; name: string };

type Props = {
    businessDate: string;
    guests: Option[];
    companies: Option[];
    canCompany: boolean;
    urls: { index: string; store: string };
};

export default function EventCreate({ businessDate, guests, companies, canCompany, urls }: Props) {
    const [payerMode, setPayerMode] = useState<'new_guest' | 'guest' | 'company'>('new_guest');
    const form = useForm({
        name: '',
        starts_on: businessDate,
        ends_on: businessDate,
        status: 'confirmed',
        payer_guest_id: guests[0] ? String(guests[0].id) : '',
        payer_company_id: companies[0] ? String(companies[0].id) : '',
        new_guest_name: '',
        new_guest_phone: '',
        notes: '',
    });

    const canTentative = form.data.starts_on > businessDate;
    const statusItems = canTentative
        ? [
              { value: 'confirmed', label: 'Confirmed' },
              { value: 'tentative', label: 'Tentative' },
          ]
        : [{ value: 'confirmed', label: 'Confirmed' }];
    const guestItems = guests.map((g) => ({ value: String(g.id), label: g.name }));
    const companyItems = companies.map((c) => ({ value: String(c.id), label: c.name }));
    const errors = form.errors as Record<string, string | undefined>;

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            name: d.name,
            starts_on: d.starts_on,
            ends_on: d.ends_on,
            status: canTentative ? d.status : 'confirmed',
            payer_guest_id: payerMode === 'guest' && d.payer_guest_id ? Number(d.payer_guest_id) : null,
            payer_company_id: payerMode === 'company' && d.payer_company_id ? Number(d.payer_company_id) : null,
            new_guest_name: payerMode === 'new_guest' ? d.new_guest_name : '',
            new_guest_phone: payerMode === 'new_guest' && d.new_guest_phone ? d.new_guest_phone : null,
            notes: d.notes || null,
        }));
        form.post(urls.store);
    }

    return (
        <AppLayout
            title="New event"
            actions={
                <Link href={urls.index} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    Back to events
                </Link>
            }
        >
            <Head title="New event" />
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>New event</CardTitle>
                    <CardDescription>
                        A bill for people who are not staying: a wedding dinner, a meeting or a walk-in. It gets its own
                        folio.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <form onSubmit={submit} className="flex flex-col gap-4">
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="ev-name">Event name</Label>
                            <Input
                                id="ev-name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                placeholder="e.g. Lim & Tan wedding dinner"
                                required
                            />
                            {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-3">
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="ev-start">Starts on</Label>
                                <Input
                                    id="ev-start"
                                    type="date"
                                    value={form.data.starts_on}
                                    onChange={(e) => {
                                        const start = e.target.value;
                                        form.setData((prev) => ({
                                            ...prev,
                                            starts_on: start,
                                            ends_on: prev.ends_on < start ? start : prev.ends_on,
                                            status: start <= businessDate ? 'confirmed' : prev.status,
                                        }));
                                    }}
                                    required
                                />
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="ev-end">Ends on</Label>
                                <Input
                                    id="ev-end"
                                    type="date"
                                    value={form.data.ends_on}
                                    min={form.data.starts_on}
                                    onChange={(e) => form.setData('ends_on', e.target.value)}
                                    required
                                />
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="ev-status">Status</Label>
                                <Select
                                    name="status"
                                    items={statusItems}
                                    value={canTentative ? form.data.status : 'confirmed'}
                                    onValueChange={(v) => v && form.setData('status', v)}
                                >
                                    <SelectTrigger id="ev-status">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {statusItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        </div>
                        <div className="flex flex-col gap-2">
                            <span className="text-sm font-medium">Payer</span>
                            <div className="flex flex-wrap gap-2">
                                <Button
                                    type="button"
                                    size="sm"
                                    variant={payerMode === 'new_guest' ? 'secondary' : 'outline'}
                                    onClick={() => setPayerMode('new_guest')}
                                >
                                    New guest
                                </Button>
                                {guestItems.length > 0 && (
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant={payerMode === 'guest' ? 'secondary' : 'outline'}
                                        onClick={() => setPayerMode('guest')}
                                    >
                                        Existing guest
                                    </Button>
                                )}
                                {canCompany && companyItems.length > 0 && (
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant={payerMode === 'company' ? 'secondary' : 'outline'}
                                        onClick={() => setPayerMode('company')}
                                    >
                                        Company
                                    </Button>
                                )}
                            </div>
                            {payerMode === 'new_guest' && (
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Input
                                        value={form.data.new_guest_name}
                                        onChange={(e) => form.setData('new_guest_name', e.target.value)}
                                        placeholder="Guest name"
                                        aria-label="New guest name"
                                        required
                                    />
                                    <Input
                                        value={form.data.new_guest_phone}
                                        onChange={(e) => form.setData('new_guest_phone', e.target.value)}
                                        placeholder="Phone (optional)"
                                        aria-label="New guest phone"
                                    />
                                </div>
                            )}
                            {payerMode === 'guest' && (
                                <Select
                                    name="payer_guest_id"
                                    items={guestItems}
                                    value={form.data.payer_guest_id}
                                    onValueChange={(v) => v && form.setData('payer_guest_id', v)}
                                >
                                    <SelectTrigger aria-label="Existing guest">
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
                            )}
                            {payerMode === 'company' && (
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
                            <Label htmlFor="ev-notes">Notes (optional)</Label>
                            <Input
                                id="ev-notes"
                                value={form.data.notes}
                                onChange={(e) => form.setData('notes', e.target.value)}
                                placeholder="e.g. Vegetarian menu for 20 guests"
                            />
                        </div>
                        {errors.facility && (
                            <p role="alert" className="text-xs text-destructive">
                                {errors.facility}
                            </p>
                        )}
                        <div className="flex gap-2">
                            <Button type="submit" loading={form.processing}>
                                Create event
                            </Button>
                            <Link href={urls.index} className={buttonVariants({ variant: 'outline' })}>
                                Cancel
                            </Link>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
