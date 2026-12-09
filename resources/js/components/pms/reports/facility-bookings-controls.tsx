import { Link } from '@inertiajs/react';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { buttonVariants } from '@/components/ui/button';

export type FacilityReportMeta = {
    tab: string;
    showTabs: boolean;
    options: { id: number; name: string; kind: string; available: boolean }[];
    facilities: string;
    statuses: string[];
};

export function facilityReportPayload(
    filters: Record<string, string | number | boolean>,
    meta?: FacilityReportMeta,
): Record<string, string | number | boolean> {
    if (!meta) return filters;
    return { ...filters, tab: meta.tab, facilities: meta.facilities, statuses: meta.statuses.join(',') };
}

export function FacilityBookingsTabs({
    path,
    from,
    to,
    meta,
}: {
    path: string;
    from: string;
    to: string;
    meta: FacilityReportMeta;
}) {
    if (!meta.showTabs) return null;
    const statuses = meta.statuses.join(',');
    return (
        <nav aria-label="Activities and facilities" className="flex flex-wrap gap-2">
            {[
                ['all', 'All'],
                ['activities', 'Activities'],
                ['facilities', 'Facilities'],
            ].map(([tab, label]) => {
                const query = new URLSearchParams({ from, to });
                if (tab !== 'all') query.set('tab', tab);
                if (statuses) query.set('statuses', statuses);
                const active = meta.tab === tab;
                return (
                    <Link
                        key={tab}
                        href={`${path}?${query.toString()}`}
                        aria-current={active ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: active ? 'secondary' : 'ghost' })}
                    >
                        {label}
                    </Link>
                );
            })}
        </nav>
    );
}

export function FacilityBookingsFilterInputs({ meta }: { meta: FacilityReportMeta }) {
    return (
        <>
            {meta.tab !== 'all' && <input type="hidden" name="tab" value={meta.tab} />}
            {meta.facilities && <input type="hidden" name="facilities" value={meta.facilities} />}
            <div className="flex flex-col gap-1">
                <Label htmlFor="report-statuses">Statuses</Label>
                <Input
                    id="report-statuses"
                    name="statuses"
                    defaultValue={meta.statuses.join(',')}
                    placeholder="tentative,confirmed"
                />
            </div>
        </>
    );
}
