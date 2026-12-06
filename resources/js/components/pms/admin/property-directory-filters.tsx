import { Form, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type Option = { value: string; label: string };
type Filters = { search: string; status: string; type: string; partner: string; page: number };

const statuses = [
    { value: '', label: 'All statuses' },
    { value: 'onboarding', label: 'Onboarding' },
    { value: 'pending_approval', label: 'Pending approval' },
    { value: 'live', label: 'Live' },
    { value: 'rejected', label: 'Sent back' },
    { value: 'suspended', label: 'Suspended' },
];

export function PropertyDirectoryFilters({
    filters,
    types,
    partners,
}: {
    filters: Filters;
    types: Option[];
    partners: Option[];
}) {
    return (
        <Form action="/admin/properties" method="get" className="flex flex-wrap items-end gap-3">
            <div className="flex flex-col gap-1.5">
                <Label htmlFor="property-search">Search properties</Label>
                <Input
                    id="property-search"
                    name="search"
                    defaultValue={filters.search}
                    placeholder="Code, name or city"
                />
            </div>
            <FilterSelect name="status" label="Status" value={filters.status} items={statuses} />
            <FilterSelect
                name="type"
                label="Type"
                value={filters.type}
                items={[{ value: '', label: 'All types' }, ...types]}
            />
            <FilterSelect
                name="partner"
                label="Partner"
                value={filters.partner}
                items={[{ value: '', label: 'All partners' }, { value: 'direct', label: 'Direct' }, ...partners]}
            />
            <Button type="submit" variant="outline">
                Filter
            </Button>
        </Form>
    );
}

function FilterSelect({ name, label, value, items }: { name: string; label: string; value: string; items: Option[] }) {
    return (
        <div className="flex flex-col gap-1.5">
            <Label htmlFor={`directory-${name}`}>{label}</Label>
            <Select name={name} items={items} defaultValue={value}>
                <SelectTrigger id={`directory-${name}`}>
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
        </div>
    );
}

export function PropertyDirectoryPages({ filters, more }: { filters: Filters; more: boolean }) {
    const { page, ...params } = filters;
    const url = (next: number) => `/admin/properties?${new URLSearchParams({ ...params, page: String(next) })}`;
    return (
        <div className="flex gap-2">
            {page > 1 && (
                <Link href={url(page - 1)} className={buttonVariants({ variant: 'outline' })}>
                    Previous
                </Link>
            )}
            {more && (
                <Link href={url(page + 1)} className={buttonVariants({ variant: 'outline' })}>
                    Next
                </Link>
            )}
        </div>
    );
}
