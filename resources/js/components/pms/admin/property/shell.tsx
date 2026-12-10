import { Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import type { ReactNode } from 'react';

import { PropertyActionsMenu } from '@/components/pms/admin/property/actions-menu';
import { PropertyTabs, tabLabels, type PropertyTab } from '@/components/pms/admin/property/property-tabs';
import type { Shell } from '@/components/pms/admin/property/types';
import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { buttonVariants } from '@/components/ui/button';
import { AppLayout } from '@/layouts/app-layout';

// The header and tab bar every per-property admin page shares.
export function PropertyShell({ shell, tab, children }: { shell: Shell; tab: PropertyTab; children: ReactNode }) {
    const place = [shell.code, shell.type, shell.city].filter(Boolean).join(' · ');
    return (
        <AppLayout
            title={shell.name}
            description={`${place} · ${shell.partner ? 'Managed by ' + shell.partner : 'Direct property'}`}
            titleLeading={
                <Link
                    href="/admin/properties"
                    aria-label="Back to all properties"
                    title="Back to all properties"
                    className="mt-0.5 grid size-10 shrink-0 place-items-center rounded-xl border bg-card text-muted-foreground shadow-xs transition-colors hover:bg-muted hover:text-foreground"
                >
                    <ArrowLeft aria-hidden className="size-5" />
                </Link>
            }
            titleTrailing={<PropertyStatusDot badge={shell.status} pill compact />}
            actions={
                <div className="flex flex-wrap items-center gap-2">
                    {shell.can_review && (
                        <Link
                            href={`/admin/properties/${shell.code}/go-live`}
                            className={buttonVariants({ size: 'lg' }) + ' sm:h-10'}
                        >
                            Review go-live request
                        </Link>
                    )}
                    <PropertyActionsMenu shell={shell} />
                </div>
            }
        >
            <Head title={`Admin · ${shell.name} · ${tabLabels[tab]}`} />
            <PropertyTabs shell={shell} tab={tab} />
            {children}
        </AppLayout>
    );
}
