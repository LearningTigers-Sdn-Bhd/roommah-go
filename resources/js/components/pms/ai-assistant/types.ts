import type { BadgeData } from '@/types/pms';

export type AiAssistantTab = 'general' | 'places' | 'capabilities' | 'usage';

export type AiAssistantStatus = {
    hasKey: boolean;
    maskedKey: string;
    keyStatus: BadgeData;
    keyCheckedAt: string | null;
    placesOn: number;
    placesTotal: number;
    chatApiAllowed: boolean;
    chatApiConnections: number;
    spentUsd: string;
    capUsd: string | null;
    capPercent: number | null;
};

export type AiScopeItem = {
    scope: string;
    label: string;
    description: string;
    note: string;
    enabled: boolean;
};

export type AiUsageReport = {
    month: string;
    thisMonth: string;
    spentUsd: string;
    capPercent: number | null;
    turns: number;
    threads: number;
    currency: string;
    places: { label: string; turns: number; spentUsd: string }[];
    languages: { language: string | null; threads: number }[];
    outcomes: { outcome: BadgeData; turns: number }[];
    tools: { label: string; runs: number; failures: number }[];
    bookings: {
        id: number;
        reference: string;
        status: BadgeData;
        bookedAt: string;
        unitTotal: string;
        url: string;
    }[];
    bookedUnitTotal: string;
};
