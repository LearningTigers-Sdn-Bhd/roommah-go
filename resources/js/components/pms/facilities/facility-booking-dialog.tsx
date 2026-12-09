import { useForm } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';
import { type BookingFormState, FacilityBookingFields } from './facility-booking-fields';
import type { ChargeToOption, FacilityBookingRow, FacilityOption, FacilityQuote } from './types';

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    bookUrl: string;
    quoteUrl: string;
    currency: string;
    defaultDate: string;
    facilities: FacilityOption[];
    eventId?: number;
    stayId?: number;
    chargeToOptions?: ChargeToOption[];
    editing?: FacilityBookingRow | null;
};

export function FacilityBookingDialog({
    open,
    onOpenChange,
    bookUrl,
    quoteUrl,
    currency,
    defaultDate,
    facilities,
    eventId,
    stayId,
    chargeToOptions = [],
    editing,
}: Props) {
    const [quote, setQuote] = useState<FacilityQuote | null>(null);
    const first = facilities[0];
    const form = useForm<BookingFormState>({
        facility_id: first?.id ?? 0,
        booking_date: defaultDate,
        starts_at: first?.sessions[0]?.starts_at ?? '09:00',
        ends_at: first?.sessions[0]?.ends_at ?? '11:00',
        adults: 1,
        children: 0,
        private: false,
        unit_amount: first?.list_price ?? '',
        charge_to: '',
        notes: '',
    });

    const selected = useMemo(
        () => facilities.find((f) => f.id === form.data.facility_id) ?? first,
        [facilities, form.data.facility_id, first],
    );

    useEffect(() => {
        if (!open) return;
        setQuote(null);
        if (editing) {
            form.setData({
                facility_id: editing.facility_id,
                booking_date: editing.booking_date,
                starts_at: editing.starts_at,
                ends_at: editing.ends_at,
                adults: Math.max(0, editing.quantity - editing.children),
                children: editing.children,
                private: editing.private,
                unit_amount: editing.unit_amount ?? '',
                charge_to: `f${editing.folio_id}`,
                notes: editing.notes ?? '',
            });
        } else if (first) {
            form.setData({
                facility_id: first.id,
                booking_date: defaultDate,
                starts_at: first.sessions[0]?.starts_at ?? '09:00',
                ends_at: first.sessions[0]?.ends_at ?? '11:00',
                adults: 1,
                children: 0,
                private: false,
                unit_amount: first.list_price ?? '',
                charge_to: '',
                notes: '',
            });
        }
        form.clearErrors();
    }, [open, editing]);

    const quantity = selected?.booked_by === 'person' ? form.data.adults + form.data.children : form.data.adults;

    useEffect(() => {
        if (!open || !selected || quantity < 1) return;
        const timer = window.setTimeout(async () => {
            try {
                const csrf = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
                const res = await fetch(quoteUrl, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrf },
                    body: JSON.stringify({
                        event_id: eventId ?? null,
                        stay_id: stayId ?? null,
                        booking_id: editing?.id ?? 0,
                        facility_id: selected.id,
                        booking_date: form.data.booking_date,
                        starts_at: form.data.starts_at,
                        ends_at: form.data.ends_at,
                        quantity,
                        children: selected.booked_by === 'person' ? form.data.children : 0,
                        private: form.data.private,
                        unit_amount: form.data.unit_amount === '' ? null : form.data.unit_amount,
                        charge_to: form.data.charge_to,
                    }),
                });
                if (res.ok) setQuote((await res.json()) as FacilityQuote);
            } catch {
                // Keep dialog usable when quote cannot load.
            }
        }, 250);
        return () => window.clearTimeout(timer);
    }, [
        open,
        selected?.id,
        form.data.booking_date,
        form.data.starts_at,
        form.data.ends_at,
        quantity,
        form.data.children,
        form.data.private,
        form.data.unit_amount,
        form.data.charge_to,
    ]);

    function pickFacility(id: number) {
        const next = facilities.find((f) => f.id === id);
        if (!next) return;
        form.setData((prev) => ({
            ...prev,
            facility_id: next.id,
            starts_at: next.sessions[0]?.starts_at ?? prev.starts_at,
            ends_at: next.sessions[0]?.ends_at ?? prev.ends_at,
            private: false,
            children: next.booked_by === 'person' ? prev.children : 0,
            unit_amount: next.list_price ?? '',
        }));
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        if (!selected) return;
        form.transform((d) => ({
            event_id: eventId ?? null,
            stay_id: stayId ?? null,
            facility_id: d.facility_id,
            booking_date: d.booking_date,
            starts_at: d.starts_at,
            ends_at: d.ends_at,
            quantity,
            children: selected.booked_by === 'person' ? d.children : 0,
            private: d.private,
            unit_amount: d.unit_amount === '' ? null : d.unit_amount,
            charge_to: d.charge_to,
            notes: d.notes || null,
        }));
        const opts = { preserveScroll: true, onSuccess: () => onOpenChange(false) };
        if (editing) form.put(`${bookUrl}/${editing.id}`, opts);
        else form.post(bookUrl, opts);
    }

    const errors = form.errors as Record<string, string | undefined>;
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{editing ? 'Edit booking' : 'Book activity or facility'}</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} className="flex flex-col">
                    <DialogPanel className="flex flex-col gap-3">
                        <FacilityBookingFields
                            data={form.data}
                            setData={(patch) => form.setData((prev) => ({ ...prev, ...patch }))}
                            selected={selected}
                            facilities={facilities}
                            chargeToOptions={chargeToOptions}
                            currency={currency}
                            isEditing={Boolean(editing)}
                            onPickFacility={pickFacility}
                        />
                        {quote?.holds && quote.holds.length > 0 && (
                            <div className="rounded-md border border-warning/40 bg-warning/10 p-2 text-xs">
                                {quote.holds.map((h, i) => (
                                    <p key={i}>
                                        Held {h.starts_at}–{h.ends_at} ({h.owner}, Tentative).
                                    </p>
                                ))}
                            </div>
                        )}
                        {quote?.charge && (
                            <p className="text-sm font-medium tabular-nums">
                                {quote.charge.breakdown}: {currency} {quote.charge.amount}
                                {quote.charge.taxes.map((t) => ` + ${t.name} ${t.amount}`).join('')}
                            </p>
                        )}
                        {(quote?.refusal || errors.facility || errors.children) && (
                            <p role="alert" className="text-xs text-destructive">
                                {quote?.refusal || errors.facility || errors.children}
                            </p>
                        )}
                    </DialogPanel>
                    <DialogFooter>
                        <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                        <Button
                            type="submit"
                            loading={form.processing}
                            disabled={quantity < 1 || Boolean(quote?.refusal)}
                        >
                            {editing ? 'Save booking' : 'Book'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
