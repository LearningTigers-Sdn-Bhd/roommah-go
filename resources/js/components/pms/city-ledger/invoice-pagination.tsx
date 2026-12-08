import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export function InvoicePagination({
    page,
    more,
    href,
}: {
    page: number;
    more: boolean;
    href: (page: number) => string;
}) {
    if (page === 1 && !more) return null;
    const button = buttonVariants({ variant: 'outline', size: 'sm' });
    return (
        <nav aria-label="Pagination" className="flex items-center gap-3">
            {page > 1 && (
                <Link className={button} href={href(page - 1)}>
                    Previous
                </Link>
            )}
            <span className="text-sm text-muted-foreground tabular-nums">Page {page}</span>
            {more && (
                <Link className={button} href={href(page + 1)}>
                    Next
                </Link>
            )}
        </nav>
    );
}
