import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';
import type { ComponentProps, ReactNode } from 'react';

export function CommissionField({ label, ...props }: ComponentProps<typeof Input> & { label: string }) {
    return (
        <label className="grid gap-1.5 text-sm font-medium">
            {label}
            <Input {...props} />
        </label>
    );
}

export function FinanceSelect({ label, children, ...props }: ComponentProps<'select'> & { label: string }) {
    return (
        <label className="grid gap-1.5 text-sm font-medium">
            {label}
            <select {...props} className={cn('h-9 rounded-lg border bg-background px-2 font-normal', props.className)}>
                {children}
            </select>
        </label>
    );
}

export function FinanceFormErrors({ errors }: { errors: Record<string, string> }) {
    return Object.entries(errors).map(([field, message]) => (
        <p className="text-sm text-destructive" key={field}>
            {message}
        </p>
    ));
}

export function ServiceOptions({ children }: { children?: ReactNode }) {
    return (
        <>
            {children}
            <option value="booking_engine">Booking engine</option>
            <option value="channel_manager">Channel manager</option>
        </>
    );
}

export const voucherStatuses = {
    draft: 'Draft',
    approved: 'Approved',
    paid: 'Paid',
    carried_forward: 'Carried forward',
} as const;

export type Voucher = {
    id: number;
    number: string;
    period_start: string;
    period_end: string;
    due_on: string;
    amount: string;
    status: keyof typeof voucherStatuses;
    paid_on: string | null;
    paid_reference: string | null;
    property_code?: string;
};

export type Bank = {
    bank_name: string;
    beneficiary: string;
    last_four: string;
};

export function formatMoney(amount: string, currency = 'MYR') {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency }).format(Number(amount));
}

export function serviceName(service: string) {
    return service === 'booking_engine' ? 'Booking engine' : 'Channel manager';
}
