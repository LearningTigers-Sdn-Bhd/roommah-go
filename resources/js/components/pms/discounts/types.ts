export type Discount = {
    id: number;
    name: string;
    code: string;
    type: string;
    value: string | null;
    allow_override: boolean;
    scope: string;
    active: boolean;
    transaction_code_ids: number[];
    posting_code_id: number;
};

export type DiscountOptions = {
    types: { value: string; label: string }[];
    scopes: { value: string; label: string }[];
    charges: { id: number; name: string }[];
    currency: string;
};
