export const einvoiceStatuses = {
    preparing: 'Preparing',
    submitted: 'Being checked',
    valid: 'Valid',
    rejected: 'Rejected',
    cancelled: 'Cancelled',
} as const;

export const einvoiceKinds = {
    invoice: 'E-invoice',
    credit_note: 'Credit note',
    refund_note: 'Refund note',
    monthly: 'Monthly summary',
} as const;

export type EInvoiceDocument = {
    id: number;
    folio_id: number | null;
    original_id: number | null;
    number: string;
    month: string | null;
    kind: keyof typeof einvoiceKinds;
    status: keyof typeof einvoiceStatuses;
    total: string;
    buyer_name: string;
    sandbox: boolean;
    uuid: string | null;
    created_at: string;
    validated_at: string | null;
    cancelled_at: string | null;
    status_message: string | null;
};

export function formatInvoiceTime(value: string) {
    return new Intl.DateTimeFormat('en-MY', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'Asia/Kuala_Lumpur',
    }).format(new Date(value));
}
