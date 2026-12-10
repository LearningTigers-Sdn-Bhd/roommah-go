import { router } from '@inertiajs/react';
import { Search } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type Option = { value: string; label: string };
export type DirectoryFilters = {
    search: string;
    status: string;
    type: string;
    partner: string;
    sort: string;
    dir: string;
    page: number;
};

export function directoryUrl(filters: DirectoryFilters, changes: Partial<DirectoryFilters> = {}) {
    const { page, ...params } = { ...filters, ...changes };
    const query = new URLSearchParams(Object.entries(params).filter(([, value]) => value !== '') as [string, string][]);
    if (page > 1) query.set('page', String(page));
    return '/admin/properties?' + query;
}

export function PropertyDirectoryFilters({
    filters,
    types,
    partners,
}: {
    filters: DirectoryFilters;
    types: Option[];
    partners: Option[];
}) {
    const [search, setSearch] = useState(filters.search);
    const timer = useRef<number>(undefined);

    // Keep the box in step when the filters change from elsewhere, such as the status tabs.
    useEffect(() => setSearch(filters.search), [filters.search]);
    useEffect(() => () => window.clearTimeout(timer.current), []);

    const apply = (changes: Partial<DirectoryFilters>) =>
        router.get(
            directoryUrl(filters, { ...changes, page: 1 }),
            {},
            { preserveState: true, preserveScroll: true, replace: true },
        );

    return (
        <div
            role="search"
            className="grid gap-3 sm:grid-cols-2 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]"
        >
            <div className="relative w-full">
                <Search
                    aria-hidden
                    className="pointer-events-none absolute top-1/2 left-3 z-10 size-4.5 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                    aria-label="Search properties"
                    value={search}
                    onChange={(event) => {
                        const next = event.target.value;
                        setSearch(next);
                        window.clearTimeout(timer.current);
                        timer.current = window.setTimeout(() => apply({ search: next.trim() }), 300);
                    }}
                    placeholder="Search code, name or city"
                    className="[&_input]:ps-9 sm:[&_input]:h-10 sm:[&_input]:leading-10"
                />
            </div>
            <FilterSelect
                label="Type"
                value={filters.type}
                onChange={(type) => apply({ type })}
                items={[{ value: '', label: 'All types' }, ...types]}
            />
            <FilterSelect
                label="Partner"
                value={filters.partner}
                onChange={(partner) => apply({ partner })}
                items={[{ value: '', label: 'All partners' }, { value: 'direct', label: 'Direct' }, ...partners]}
            />
        </div>
    );
}

function FilterSelect({
    label,
    value,
    items,
    onChange,
}: {
    label: string;
    value: string;
    items: Option[];
    onChange: (value: string) => void;
}) {
    return (
        <Select items={items} value={value} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger aria-label={label} size="lg" className="sm:min-h-10">
                <SelectValue />
            </SelectTrigger>
            <SelectPopup>
                {items.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                        {item.label}
                    </SelectItem>
                ))}
            </SelectPopup>
        </Select>
    );
}
