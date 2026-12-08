export type Tone = 'neutral' | 'info' | 'success' | 'warning' | 'danger';

export type BadgeData = {
    value: string;
    label: string;
    tone: Tone;
};

export type EnumOption = {
    value: string;
    label: string;
};

export type NavItem = {
    area?: string;
    detail?: string;
    label: string;
    href: string;
};

export type AuthShared = {
    user: {
        id: number;
        name: string;
        email: string;
        isAdmin?: boolean;
        isUnitOwner?: boolean;
        isCompanyUser?: boolean;
    } | null;
    property: {
        code: string;
        name: string;
        currency: string;
        businessDate: string;
    } | null;
    nav?: NavItem[];
    switcher?: NavItem[];
};

export type OwnerPortalShared = {
    property: {
        code: string;
        name: string;
        currency: string;
        businessDate: string;
    } | null;
    properties: { code: string; name: string }[];
    nav?: NavItem[];
};

export type UnitSummary = {
    id: number;
    unit_type_id: number;
    name: string;
    status: string;
};

export type UnitTypeSummary = {
    id: number;
    name: string;
    sell_unit?: 'unit' | 'bed';
    max_adults: number;
    base_occupancy: number;
    units?: UnitSummary[];
};

export type RatePlanSummary = {
    pricing_basis?: string;
    fixed_nights?: number | null;
    package_unit?: string | null;
    unit_type_ids?: number[];
    is_complimentary?: boolean;
    company_access?: string;
    parent_rate_plan_id?: number | null;
    id: number;
    unit_type_id: number;
    name: string;
    nightly_rate: string;
    active: boolean;
};

export type StayPackageTag = {
    packageName: string;
    summaryLine: string;
};

export type StaySummary = {
    stayLabel?: string;
    id: number;
    reference: string;
    guestName: string;
    unitName: string;
    unitTypeName: string;
    ratePlanName: string;
    arrivalDate: string;
    departureDate: string;
    nights: number;
    adults: number;
    status: BadgeData;
    folioUrl: string;
    packageTag?: StayPackageTag;
};

export type FolioRowTag = 'scheduled' | 'reversed' | 'reversal' | 'refund';

export type FolioRow = {
    id: string;
    lineId: number | null;
    state: 'posted' | 'scheduled';
    level: number;
    serviceDate: string;
    postingDate: string | null;
    description: string;
    note: string | null;
    amount: string;
    tags: BadgeData[];
    canReverse: boolean;
    removesDiscount: boolean;
    reverseUrl: string | null;
    addTaxUrl: string | null;
    removeTaxUrl: string | null;
    paymentId: number | null;
    paymentMethod: string;
    refundableAmount: string | null;
    canRefund: boolean;
    refundUrl: string | null;
    canVoidPayment: boolean;
    voidPaymentUrl: string | null;
};

export type FolioStatement = {
    status: BadgeData;
    number: string | null;
    invoiceNumber: string | null;
    balance: string | null;
    projectedTotal: string;
    pendingOnlineRefundTotal: string | null;
    lineCount: number;
    currency: string;
    isOpen: boolean;
    isClosed: boolean;
    canClose: boolean;
    canReopen: boolean;
    canVoid: boolean;
    canPrintInvoice: boolean;
    unpostedNights: number;
    nextNightDate: string | null;
    canPostNext: boolean;
    rows: FolioRow[];
};

export type FolioPermissions = {
    postCharge: boolean;
    reverse: boolean;
    recordPayment: boolean;
    refund: boolean;
    refundOtherMethod: boolean;
    close: boolean;
    reopen: boolean;
    voidFolio: boolean;
    printInvoice: boolean;
    nightAudit: boolean;
    discount: boolean;
    discountOpen: boolean;
    waiveTax: boolean;
    lineTaxes: boolean;
};

export type FolioDiscountOption = {
    id: number;
    name: string;
    type: 'percent' | 'fixed' | 'open';
    value: string | null;
    allow_override: boolean;
};

export type ChargeItemOption = {
    id: number;
    name: string;
    defaultAmount: string | null;
    allowOverride: boolean;
};

export type PaymentMethodOption = {
    id: number;
    name: string;
    type: string;
    requiresReference: boolean;
};
