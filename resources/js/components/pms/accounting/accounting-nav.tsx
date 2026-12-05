import { Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';

const tabs = [
    ['connection', '', 'Connection'],
    ['accounts', '/accounts', 'Accounts'],
    ['history', '/history', 'History'],
] as const;

export function AccountingNav({
    base,
    active,
    status,
}: {
    base: string;
    active: (typeof tabs)[number][0];
    status: string;
}) {
    return (
        <div className="flex flex-wrap items-center justify-between gap-3">
            <nav aria-label="Accounting settings" className="flex flex-wrap gap-1">
                {tabs.map(([key, path, label]) => (
                    <Link
                        aria-current={key === active ? 'page' : undefined}
                        className={buttonVariants({ variant: key === active ? 'secondary' : 'ghost' })}
                        href={base + path}
                        key={key}
                    >
                        {label}
                    </Link>
                ))}
            </nav>
            <Badge variant={status === 'Needs attention' ? 'error' : 'secondary'}>{status}</Badge>
        </div>
    );
}
