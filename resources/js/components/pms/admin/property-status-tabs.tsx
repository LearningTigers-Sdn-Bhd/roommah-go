import { Link } from '@inertiajs/react';

import { directoryUrl, type DirectoryFilters } from '@/components/pms/admin/property-directory-filters';

const tabs = [
    { value: '', label: 'All' },
    { value: 'live', label: 'Live' },
    { value: 'pending_approval', label: 'Pending approval' },
    { value: 'onboarding', label: 'Onboarding' },
    { value: 'rejected', label: 'Sent back' },
    { value: 'suspended', label: 'Suspended' },
];

export function PropertyStatusTabs({
    filters,
    counts,
}: {
    filters: DirectoryFilters;
    counts: { status: string; count: number }[];
}) {
    const total = counts.reduce((sum, row) => sum + row.count, 0);
    const countOf = (status: string) =>
        status === '' ? total : (counts.find((row) => row.status === status)?.count ?? 0);
    const url = (status: string) => directoryUrl(filters, { status, page: 1 });
    return (
        <nav aria-label="Filter by status" className="flex flex-wrap gap-1.5">
            {tabs.map((tab) => (
                <Link
                    key={tab.value}
                    href={url(tab.value)}
                    aria-current={filters.status === tab.value ? 'page' : undefined}
                    className="flex items-center gap-2 rounded-full border px-3 py-1.5 text-sm font-medium transition-colors hover:bg-muted aria-[current=page]:border-primary/30 aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary"
                >
                    {tab.label}
                    <span className="text-xs tabular-nums opacity-70">{countOf(tab.value)}</span>
                </Link>
            ))}
        </nav>
    );
}
