import type { BadgeData } from '@/types/pms';

export type PropertyDetail = {
    id: number;
    code: string;
    name: string;
    status: BadgeData;
    type: string;
    country_code: string;
    currency: string;
    city: string | null;
    address: string;
    contact_email: string | null;
    contact_phone: string | null;
    legal_name: string | null;
    registration_number: string | null;
    about: string | null;
    business_date: string;
    created_at: string;
    onboarding_started_at: string | null;
    went_live_at: string | null;
    suspended_at: string | null;
    suspended_from: string;
};

export type Owner = { name: string; email: string; active: boolean };
export type Activity = { event: string; causer: string | null; at: string };
export type Stats = { units: number; staff: number; in_house: number; upcoming: number };

export const formatDate = (value: string | null) =>
    value ? new Date(value).toLocaleDateString('en-MY', { timeZone: 'Asia/Kuala_Lumpur', dateStyle: 'medium' }) : '—';

export type Shell = {
    code: string;
    name: string;
    status: BadgeData;
    type: string;
    city: string | null;
    partner: string | null;
    staff_count: number;
    channels_on: boolean;
    chat_api_on: boolean;
    can_review: boolean;
    suspended: boolean;
    can_invite_owner: boolean;
    support_staff: { id: number; name: string; email: string }[];
    support_money: boolean;
};
