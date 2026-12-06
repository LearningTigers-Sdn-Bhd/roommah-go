import type { BadgeData } from '@/types/pms';

export type PropertyCostRow = {
    stayId: number | null;
    id: number;
    name: string;
    category: string;
    categoryLabel: string;
    amount: string;
    recurrence: string;
    startsOn: string;
    endsOn: string | null;
    scope: string;
    allocation: string;
    allocationLabel: string;
    notes: string | null;
    unitIds: number[];
    unitNames: string[];
};

export type ForecastMonthItem = {
    month: string;
    label: string;
    nights: number;
    revenue: string;
    costs: string;
    net: string;
    ownerAmount: string;
};

export type StatementCostItem = {
    name: string;
    category: string;
    amount: string;
};

export type StaffStatementSnapshotLine = {
    periodId: number;
    freeStayKind?: 'owner_use' | 'complimentary';
    unitId: number;
    unitName: string;
    unitTypeName: string;
    ownedFrom: string;
    ownedTo: string;
    nights: number;
    grossRevenue: string;
    otaCommission: string;
    revenue: string;
    costs: StatementCostItem[];
    costsTotal: string;
    net: string;
    managementFeePercent: string;
    ownershipSharePercent: string;
    ownerAmount: string;
    managementFeeAmount: string;
};

export type StaffStatementSnapshot = {
    propertyName: string;
    currency: string;
    ownerName: string;
    month: string;
    monthLabel: string;
    revenueBase: string;
    lines: StaffStatementSnapshotLine[];
    totalRevenue: string;
    otaCommissionTotal: string;
    totalCosts: string;
    totalNet: string;
    ownerAmount: string;
    managementFeeAmount: string;
    ledgerPaymentsTotal: string;
    ledgerRefundsTotal: string;
};

export type StaffOwnerStatementRow = {
    ownerId: number;
    ownerName: string;
    unitCount: number;
    status: string;
    statusBadge: BadgeData;
    statementId: number | null;
    number: string | null;
    revision: number;
    revisionLabel: string;
    outOfDate: boolean;
    totalRevenue: string;
    totalCosts: string;
    totalNet: string;
    managementFeeAmount: string;
    ownerAmount: string;
    ownerAmountNegative: boolean;
    paidAmount: string;
    remainingAmount: string;
};

export type StaffOwnerStatementsPageData = {
    month: string;
    monthLabel: string;
    canIssueMonth: boolean;
    currency: string;
    rows: StaffOwnerStatementRow[];
    totalRevenue: string;
    totalCosts: string;
    totalOwnerAmount: string;
    totalManagementFee: string;
    totalPaid: string;
    pendingIssueCount: number;
};

export type StatementRevisionItem = {
    id: number;
    number: string;
    revision: number;
    revisionLabel: string;
    status: string;
    statusBadge: BadgeData;
    totalRevenue: string;
    totalCosts: string;
    ownerAmount: string;
    issuedAt: string;
    supersededAt: string | null;
    archivedAt: string | null;
};

export type OwnerPayoutBankSnap = {
    bankName: string;
    accountName: string;
    accountNumberMasked: string;
    swiftCode: string | null;
};

export type OwnerPayoutItem = {
    id: number;
    statementId: number;
    statementNumber: string;
    number: string;
    month: string;
    monthLabel: string;
    amount: string;
    paidOn: string;
    method: string;
    methodLabel: string;
    reference: string | null;
    notes: string | null;
    bankSnapshot: OwnerPayoutBankSnap | null;
    createdAt: string;
};

export type StaffOwnerStatementDetailData = {
    ownerId: number;
    ownerName: string;
    month: string;
    monthLabel: string;
    canIssueMonth: boolean;
    currency: string;
    today: string;
    bank: { bankName: string; accountName: string; accountNumber: string; swiftCode: string | null } | null;
    live: StaffStatementSnapshot;
    current: StatementRevisionItem | null;
    currentSnapshot: StaffStatementSnapshot | null;
    outOfDate: boolean;
    ownerAmountNegative: boolean;
    paidAmount: string;
    remainingAmount: string;
    canRecordPayout: boolean;
    revisions: StatementRevisionItem[];
    payouts: OwnerPayoutItem[];
};
