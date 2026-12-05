export type PropertyCostRow = {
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
