import type { BadgeData } from '@/types/pms';

export type EnumOption = {
    value: string;
    label: string;
};

export type CompanyRow = {
    id: number;
    name: string;
    type: string;
    typeLabel: string;
    market: string | null;
    marketLabel: string | null;
    creditLimit: string | null;
    paymentTermsDays: number | null;
    directBillEnabled: boolean;
    status: BadgeData;
    showUrl: string;
    exposure: string;
    overLimit: boolean;
};

export type CompanyDetail = {
    credit: {
        openAr: string;
        openFolios: string;
        exposure: string;
        limit: string | null;
        headroom: string | null;
        overLimit: boolean;
    };
    id: number;
    name: string;
    type: string;
    typeLabel: string;
    market: string | null;
    marketLabel: string | null;
    contactEmail: string | null;
    contactPhone: string | null;
    brn: string | null;
    tin: string | null;
    sstRegistrationNumber: string | null;
    billingAddressLine1: string | null;
    billingAddressLine2: string | null;
    billingCity: string | null;
    billingStateCode: string | null;
    billingPostalCode: string | null;
    billingCountryCode: string | null;
    billingAddress: string;
    creditLimit: string | null;
    paymentTermsDays: number | null;
    directBillEnabled: boolean;
    paysCollectedTaxes: boolean;
    paymentScheduleEnabled: boolean;
    agentDepositPercent: number | null;
    agentDepositHours: number | null;
    agentFullPaymentDays: number | null;
    profileManagedByCompany: boolean;
    status: BadgeData;
};

export type AgentPaymentDefaults = {
    depositPercent: number;
    depositHours: number;
    fullPaymentDays: number;
};

export type CompanyBulkRow = {
    portal_email: string;
    portal_cancel_cutoff_days: string;
    key: number;
    name: string;
    type: string;
    market: string;
    contact_email: string;
    contact_phone: string;
    credit_limit: string;
    payment_terms_days: string;
    direct_bill_enabled: boolean;
    brn: string;
    tin: string;
    sst_registration_number: string;
    billing_address_line1: string;
    billing_address_line2: string;
    billing_city: string;
    billing_postal_code: string;
    billing_state_code: string;
    billing_country_code: string;
    problems?: Record<string, string>;
};

export type CompanyUrls = {
    index: string;
    details: string;
    credit: string;
    rates: string;
    portal: string;
    payments: string;
    paymentSlips: string;
    statement: string;
    saveDetail: string;
    saveBill: string;
    saveCredit: string;
    suspend: string;
    reactivate: string;
};
