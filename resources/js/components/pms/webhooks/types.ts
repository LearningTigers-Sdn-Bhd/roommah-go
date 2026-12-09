import type { BadgeData } from '@/types/pms';

export type WebhookEvent = {
    value: string;
    label: string;
    group: string;
};

export type WebhookEndpoint = {
    id: number;
    name: string;
    url: string;
    is_active: boolean;
    failing_since: string | null;
    disabled_reason: string | null;
    events: { event: string }[] | null;
};

export type WebhookDelivery = {
    id: number;
    event: string;
    event_id: string;
    webhook_endpoint_id: number;
    is_test: boolean;
    status: string;
    attempts: number;
    response_status: number | null;
    error: string | null;
    created_at: string;
    next_attempt_at: string | null;
};

export type WebhookAttempt = {
    id: number;
    attempt: number;
    response_status: number | null;
    error: string | null;
    duration_ms: number;
    attempted_at: string;
};

export type WebhookStatus = BadgeData;
export type WebhookPage<T> = {
    data: T[];
    prev_page_url: string | null;
    next_page_url: string | null;
};
