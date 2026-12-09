import type { BadgeData } from '@/types/pms';

export type CalendarUnit = {
    id: number;
    name: string;
    unitTypeId: number;
    unitTypeName: string;
    unitGroupId: number | null;
    unitGroupName: string;
    housekeepingStatus: string;
    housekeepingLabel: string;
    status: string;
};

export type CalendarOption = {
    id: number;
    name: string;
};

export type CalendarStay = {
    id: number;
    reference: string;
    shortCode: string | null;
    guestName: string;
    unitId: number;
    unitTypeId: number;
    ratePlanId: number;
    dayUseLabel?: string;
    dayUseStart?: number;
    dayUseEnd?: number;
    arrivalDate: string;
    departureDate: string;
    nights: number;
    adults: number;
    children: number;
    status: BadgeData;
    totalAmount: string;
    folioBalance: string;
    balanceDue: boolean;
    canEdit: boolean;
    canDragStart: boolean;
    stayUrl: string;
    folioUrl: string;
};

export type CalendarBlock = {
    id: number;
    unitId: number;
    reason: string;
    label: string;
    notes: string;
    startsOn: string;
    endsOn: string;
};

export type CalendarDayOccupancy = {
    date: string;
    occupied: number;
    blocked: number;
    total: number;
    available: number;
    occupancyPct: number;
};

export type CalendarRateMap = {
    planId: number;
    planName: string;
    rates: Record<number, Record<string, string | null>>;
};

export type CalendarFacilityRow = {
    id: number;
    name: string;
    kind: 'activity' | 'facility';
    bookedBy: 'item' | 'person';
    capacity: number;
    single: boolean;
    active: boolean;
};

export type CalendarFacilityCell = {
    facilityId: number;
    date: string;
    booked: number;
    full: boolean;
    bookings: number;
    tentative: number;
};

export type StayCalendarData = {
    start: string;
    end: string;
    days: number;
    businessDate: string;
    currency: string;
    dates: string[];
    units: CalendarUnit[];
    unitTypes: CalendarOption[];
    unitGroups: CalendarOption[];
    stays: CalendarStay[];
    blocks: CalendarBlock[];
    ratePlans: CalendarRateMap[];
    occupancy: CalendarDayOccupancy[];
    facilities?: CalendarFacilityRow[] | null;
    facilityCells?: CalendarFacilityCell[];
};

export type TimelinePreview = {
    available: boolean;
    unitId: number;
    unitName: string;
    unitTypeName: string;
    oldArrival: string;
    oldDeparture: string;
    newArrival: string;
    newDeparture: string;
    addedNights: number;
    removedNights: number;
    oldTotal: string;
    newTotal: string;
    priceDelta: string;
    restricted: boolean;
    restrictions?: { code: string; date: string; message: string }[];
    error?: string;
};

export type PendingTimelineChange = {
    stay: CalendarStay;
    unitId: number;
    arrivalDate: string;
    departureDate: string;
    preview: TimelinePreview | null;
    loading: boolean;
};

export function addDaysISO(iso: string, delta: number): string {
    const [y, m, d] = iso.split('-').map(Number);
    const dt = new Date(Date.UTC(y, m - 1, d + delta));
    return dt.toISOString().slice(0, 10);
}

export function diffDaysISO(from: string, to: string): number {
    const [y1, m1, d1] = from.split('-').map(Number);
    const [y2, m2, d2] = to.split('-').map(Number);
    return Math.round((Date.UTC(y2, m2 - 1, d2) - Date.UTC(y1, m1 - 1, d1)) / 86400000);
}
