import type { BadgeData, EnumOption } from '@/types/pms';

export type FacilityKind = 'activity' | 'facility';
export type FacilityBookedBy = 'item' | 'person';

export type FacilitySession = {
    id: number;
    starts_at: string;
    ends_at: string;
};

export type FacilityRow = {
    id: number;
    kind: FacilityKind;
    name: string;
    code: string;
    booked_by: FacilityBookedBy;
    capacity: number;
    rate_basis: string;
    rate_label: string;
    default_amount: string | null;
    private_amount: string | null;
    needs_guide: boolean;
    needs_boat: boolean;
    position: number;
    active: boolean;
    tax_ids: number[];
    session_times: string[];
};

export type FacilityOption = {
    id: number;
    name: string;
    kind: FacilityKind;
    booked_by: FacilityBookedBy;
    capacity: number;
    rate_label: string;
    list_price: string | null;
    private_price: string | null;
    sessions: FacilitySession[];
};

export type ChargeToOption = {
    value: string;
    label: string;
};

export type FacilityBookingRow = {
    id: number;
    facility_id: number;
    facility: string;
    kind: FacilityKind;
    booked_by: FacilityBookedBy;
    booking_date: string;
    starts_at: string;
    ends_at: string;
    quantity: number;
    children: number;
    private: boolean;
    unit_amount: string | null;
    status: string;
    notes: string | null;
    folio_id: number;
    folio_label: string;
    posted: boolean;
    amount: string | null;
    status_badge: BadgeData;
};

export type FacilityQuote = {
    charge: {
        quantity: number;
        unit_amount: string;
        amount: string;
        tax: string;
        total: string;
        breakdown: string;
        taxes: { name: string; amount: string }[];
    } | null;
    list_price: string | null;
    refusal: string;
    refusal_code: string;
    holds: { starts_at: string; ends_at: string; owner: string }[];
    places_left: number | null;
};

export type TaxOption = { id: number; name: string };

export type FacilitySettingsShared = {
    kind: FacilityKind;
    basePath: string;
    taxes: TaxOption[];
    bookedByOptions: EnumOption[];
    rateBasisOptions: Record<FacilityBookedBy, EnumOption[]>;
    currency: string;
};
