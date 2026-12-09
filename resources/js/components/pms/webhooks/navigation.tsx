import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export function WebhookTabs({ base, active }: { base: string; active: 'endpoints' | 'deliveries' }) {
    return (
        <nav aria-label="Webhooks" className="flex gap-2 border-b pb-3">
            <Link
                href={base}
                aria-current={active === 'endpoints' ? 'page' : undefined}
                className={buttonVariants({ variant: active === 'endpoints' ? 'secondary' : 'ghost' })}
            >
                Endpoints
            </Link>
            <Link
                href={`${base}/deliveries`}
                aria-current={active === 'deliveries' ? 'page' : undefined}
                className={buttonVariants({ variant: active === 'deliveries' ? 'secondary' : 'ghost' })}
            >
                Deliveries
            </Link>
        </nav>
    );
}

export function WebhookPagination({ previous, next }: { previous: string | null; next: string | null }) {
    if (!previous && !next) return null;
    const className = buttonVariants({ variant: 'outline', size: 'sm' });
    return (
        <nav aria-label="Pagination" className="flex gap-2">
            {previous && (
                <Link href={previous} className={className}>
                    Previous
                </Link>
            )}
            {next && (
                <Link href={next} className={className}>
                    Next
                </Link>
            )}
        </nav>
    );
}
