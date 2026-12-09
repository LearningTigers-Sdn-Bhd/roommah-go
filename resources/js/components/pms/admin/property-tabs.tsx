import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export function AdminPropertyTabs({
    code,
    channels,
    current,
}: {
    code: string;
    channels: boolean;
    current: 'features' | 'channels';
}) {
    const base = `/admin/properties/${code}`;
    return (
        <nav aria-label="Property tabs" className="flex flex-wrap items-center gap-2">
            <Link href="/admin/properties" className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                All properties
            </Link>
            <Link
                href={base + '/features'}
                aria-current={current === 'features' ? 'page' : undefined}
                className={buttonVariants({ size: 'sm', variant: current === 'features' ? 'secondary' : 'ghost' })}
            >
                Features
            </Link>
            {channels && (
                <Link
                    href={base + '/channels'}
                    aria-current={current === 'channels' ? 'page' : undefined}
                    className={buttonVariants({ size: 'sm', variant: current === 'channels' ? 'secondary' : 'ghost' })}
                >
                    Channels
                </Link>
            )}
        </nav>
    );
}
