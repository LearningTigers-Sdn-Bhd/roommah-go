import { Link } from '@inertiajs/react';
import { ArrowRight } from 'lucide-react';

import { CardHeader, CardTitle } from '@/components/ui/card';

export function DashboardCardHeader({
    title,
    description,
    href,
    linkLabel = 'View all',
}: {
    title: string;
    description: string;
    href?: string;
    linkLabel?: string;
}) {
    return (
        <CardHeader className="flex flex-row items-start justify-between gap-3 p-4 sm:p-5">
            <div className="grid gap-1">
                <CardTitle>{title}</CardTitle>
                <p className="text-sm text-muted-foreground">{description}</p>
            </div>
            {href && (
                <Link
                    href={href}
                    className="flex shrink-0 items-center gap-1 text-sm font-medium text-primary hover:underline"
                >
                    {linkLabel} <ArrowRight aria-hidden className="size-4" />
                </Link>
            )}
        </CardHeader>
    );
}
