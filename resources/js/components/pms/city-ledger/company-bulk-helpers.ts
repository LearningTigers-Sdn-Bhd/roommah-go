import type { CompanyBulkRow } from '@/components/pms/city-ledger/types';

export const BULK_MODE_STORAGE_KEY = 'roommah.city-ledger.companies.bulk-mode';

export function emptyBulkRow(key: number): CompanyBulkRow {
    return {
        key,
        name: '',
        type: 'corporate',
        market: '',
        contact_email: '',
        portal_email: '',
        portal_cancel_cutoff_days: '',
        contact_phone: '',
        credit_limit: '',
        payment_terms_days: '',
        direct_bill_enabled: true,
        brn: '',
        tin: '',
        sst_registration_number: '',
        billing_address_line1: '',
        billing_address_line2: '',
        billing_city: '',
        billing_postal_code: '',
        billing_state_code: '',
        billing_country_code: '',
    };
}

export function hasDetailedValues(row: CompanyBulkRow): boolean {
    return Boolean(
        row.brn ||
        row.tin ||
        row.sst_registration_number ||
        row.billing_address_line1 ||
        row.billing_address_line2 ||
        row.billing_city ||
        row.billing_postal_code ||
        row.billing_state_code ||
        row.billing_country_code,
    );
}

export function toBulkSubmitPayload(rows: CompanyBulkRow[]) {
    return rows.map((row) => ({
        name: row.name,
        type: row.type,
        market: row.market,
        contact_email: row.contact_email,
        portal_email: row.portal_email,
        portal_cancel_cutoff_days: row.portal_cancel_cutoff_days,
        contact_phone: row.contact_phone,
        credit_limit: row.credit_limit,
        payment_terms_days: row.payment_terms_days,
        direct_bill_enabled: row.direct_bill_enabled,
        brn: row.brn,
        tin: row.tin,
        sst_registration_number: row.sst_registration_number,
        billing_address_line1: row.billing_address_line1,
        billing_address_line2: row.billing_address_line2,
        billing_city: row.billing_city,
        billing_postal_code: row.billing_postal_code,
        billing_state_code: row.billing_state_code,
        billing_country_code: row.billing_country_code,
    }));
}

export async function uploadCompanyImport(url: string, file: File) {
    const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));
    const formData = new FormData();
    formData.append('file', file);
    const response = await fetch(url, {
        method: 'POST',
        headers: { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(cookie?.slice(11) ?? '') },
        body: formData,
    });
    if (!response.ok) {
        const payload: { message?: string; errors?: Record<string, string[]> } = await response
            .json()
            .catch(() => ({}));
        return { ok: false as const, error: payload.errors?.file?.[0] ?? payload.message ?? 'Import failed.' };
    }
    const preview: { mode: 'simple' | 'detailed'; rows: Omit<CompanyBulkRow, 'key'>[] } = await response.json();
    return { ok: true as const, preview };
}
