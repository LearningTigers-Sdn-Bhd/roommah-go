import { Link } from '@inertiajs/react';
import { ArrowDown, ArrowUp, ArrowUpDown } from 'lucide-react';

import { directoryUrl, type DirectoryFilters } from '@/components/pms/admin/property-directory-filters';
import { Button } from '@/components/ui/button';
import { TableHead } from '@/components/ui/table';

export function SortHead({
    label,
    field,
    filters,
    className,
}: {
    label: string;
    field: string;
    filters: DirectoryFilters;
    className?: string;
}) {
    const active = filters.sort === field;
    const next = active && filters.dir === 'asc' ? 'desc' : 'asc';
    const Icon = !active ? ArrowUpDown : filters.dir === 'asc' ? ArrowUp : ArrowDown;
    return (
        <TableHead
            className={className}
            aria-sort={!active ? undefined : filters.dir === 'asc' ? 'ascending' : 'descending'}
        >
            <Link
                href={directoryUrl(filters, { sort: field, dir: next, page: 1 })}
                className="inline-flex items-center gap-1.5 hover:text-foreground"
            >
                {label}
                <Icon aria-hidden className={'size-3.5 ' + (active ? 'text-foreground' : 'opacity-50')} />
            </Link>
        </TableHead>
    );
}

const pageList = (page: number, last: number) => {
    const wanted = new Set([1, last, page - 1, page, page + 1].filter((n) => n >= 1 && n <= last));
    const sorted = [...wanted].sort((a, b) => a - b);
    return sorted.flatMap((n, i) => (i > 0 && n - sorted[i - 1] > 1 ? ['gap' + n, n] : [n]));
};

export function PropertyPagination({
    filters,
    total,
    pageSize,
}: {
    filters: DirectoryFilters;
    total: number;
    pageSize: number;
}) {
    const last = Math.max(1, Math.ceil(total / pageSize));
    if (total === 0) return null;
    const from = (filters.page - 1) * pageSize + 1;
    const to = Math.min(total, filters.page * pageSize);
    const go = (page: number) => directoryUrl(filters, { page });
    return (
        <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-sm text-muted-foreground">
                Showing <span className="font-medium text-foreground tabular-nums">{from}</span> to{' '}
                <span className="font-medium text-foreground tabular-nums">{to}</span> of{' '}
                <span className="font-medium text-foreground tabular-nums">{total}</span> properties
            </p>
            {last > 1 && (
                <nav aria-label="Pagination" className="flex flex-wrap items-center gap-1">
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={filters.page <= 1}
                        render={filters.page > 1 ? <Link href={go(filters.page - 1)} /> : undefined}
                    >
                        Previous
                    </Button>
                    {pageList(filters.page, last).map((item) =>
                        typeof item === 'string' ? (
                            <span key={item} aria-hidden className="px-1 text-muted-foreground">
                                …
                            </span>
                        ) : (
                            <Button
                                key={item}
                                size="sm"
                                variant={item === filters.page ? 'default' : 'outline'}
                                aria-current={item === filters.page ? 'page' : undefined}
                                render={<Link href={go(item)} />}
                            >
                                {item}
                            </Button>
                        ),
                    )}
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={filters.page >= last}
                        render={filters.page < last ? <Link href={go(filters.page + 1)} /> : undefined}
                    >
                        Next
                    </Button>
                </nav>
            )}
        </div>
    );
}
