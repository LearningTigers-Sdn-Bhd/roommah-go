import { BedDouble, CalendarClock, DoorOpen, Users, type LucideIcon } from 'lucide-react';

import { NextSteps } from '@/components/pms/admin/property/next-steps';
import { PropertyActivity, PropertyDetails } from '@/components/pms/admin/property/property-details';
import {
    PropertyLifecycle,
    PropertyOwners,
    PropertySummary,
} from '@/components/pms/admin/property/property-side-cards';
import type { Activity, Owner, PropertyDetail, Shell, Stats } from '@/components/pms/admin/property/types';
import { Card } from '@/components/ui/card';

export type OverviewProps = {
    shell: Shell;
    property: PropertyDetail;
    owners: Owner[];
    stats: Stats;
    activity: Activity[];
    bookingEngine: { enabled: boolean; mode?: 'api' | 'microsite' };
};

export function OverviewTab({ shell, property, owners, stats, activity, bookingEngine }: OverviewProps) {
    const tiles: [string, string, number, LucideIcon][] = [
        ['Units', 'Rentable, not archived', stats.units, BedDouble],
        ['Team', 'Active staff members', stats.staff, Users],
        ['In house', 'Guests checked in now', stats.in_house, DoorOpen],
        ['Upcoming', 'Confirmed arrivals ahead', stats.upcoming, CalendarClock],
    ];
    return (
        <div className="grid min-w-0 gap-6">
            <NextSteps property={property} shell={shell} bookingOn={bookingEngine.enabled} />
            <Card className="min-w-0 rounded-xl">
                <div className="grid grid-cols-2 xl:grid-cols-4 [&>*]:border-b xl:[&>*]:border-b-0 xl:[&>*:not(:first-child)]:border-l [&>*:nth-child(even)]:border-l [&>*:nth-last-child(-n+2)]:border-b-0">
                    {tiles.map(([label, note, value, Icon]) => (
                        <div key={label} className="grid gap-4 p-4 sm:p-5">
                            <div className="flex items-start justify-between gap-2">
                                <div className="grid gap-0.5">
                                    <h2 className="text-sm font-medium">{label}</h2>
                                    <p className="text-xs text-muted-foreground">{note}</p>
                                </div>
                                <span className="grid size-10 shrink-0 place-items-center rounded-full bg-primary/10 text-primary">
                                    <Icon aria-hidden className="size-5" />
                                </span>
                            </div>
                            <p className="text-3xl font-semibold tracking-tight tabular-nums">{value}</p>
                        </div>
                    ))}
                </div>
            </Card>
            <div className="grid min-w-0 items-start gap-6 xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                <div className="grid min-w-0 gap-6">
                    <PropertyDetails property={property} />
                    <PropertyActivity activity={activity} />
                </div>
                <div className="grid min-w-0 gap-6">
                    <PropertyOwners owners={owners} code={property.code} canInvite={shell.can_invite_owner} />
                    <PropertySummary shell={shell} property={property} />
                    <PropertyLifecycle property={property} />
                </div>
            </div>
        </div>
    );
}
