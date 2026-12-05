import type { BadgeData } from '@/types/pms';

export type MaskedBankAccount = {
    bankName: string;
    accountName: string;
    accountNumber: string;
    swiftCode: string | null;
};

export type BankHistoryEntry = {
    by: string;
    changedAt: string;
    changes: { field: string; from: string | null; to: string | null }[];
};

export type OwnerShareRow = {
    unitOwnerId: number;
    ownerName: string;
    sharePercent: string;
};

export type OwnershipPeriodRow = {
    id: number;
    unitId: number;
    unitName: string;
    unitTypeName: string;
    startsOn: string;
    endsOn: string | null;
    managementFeePercent: string;
    isCurrent: boolean;
    shares: OwnerShareRow[];
};

export type UnitOwnerRow = {
    id: number;
    kind: 'individual' | 'company';
    kindLabel: string;
    name: string;
    identityNumber: string | null;
    gender: string | null;
    phone: string | null;
    email: string | null;
    address: string | null;
    registrationNumber: string | null;
    picName: string | null;
    picIdentityNumber: string | null;
    picGender: string | null;
    picPhone: string | null;
    picEmail: string | null;
    notes: string | null;
    loginEmail: string | null;
    loginStatus: BadgeData | null;
    canResend: boolean;
    bank: MaskedBankAccount | null;
    bankHistory: BankHistoryEntry[];
    unitCount: number;
};

export type UnitOption = {
    id: number;
    name: string;
    unitTypeName: string;
};

export type UnitOwnersDirectoryData = {
    owners: UnitOwnerRow[];
    periods: OwnershipPeriodRow[];
    units: UnitOption[];
    defaultManagementFeePercent: string;
    today: string;
};
