import { CalendarDays, FileText, Globe, Hash, Mail, MapPin, Phone, type LucideIcon } from 'lucide-react';

import { formatDate, type Activity, type PropertyDetail } from '@/components/pms/admin/property/types';
import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';
import { Timeline } from '@/components/pms/timeline';
import { Activity as ActivityIcon } from 'lucide-react';

type Row = [LucideIcon, string, string | null];

export function PropertyDetails({ property: p }: { property: PropertyDetail }) {
    const groups: { title: string; rows: Row[] }[] = [
        {
            title: 'Profile',
            rows: [
                [Globe, 'Country', p.country_code],
                [CalendarDays, 'Business date', p.business_date],
            ],
        },
        {
            title: 'Contact',
            rows: [
                [Mail, 'Email', p.contact_email],
                [Phone, 'Phone', p.contact_phone],
                [MapPin, 'Address', p.address],
            ],
        },
        {
            title: 'Legal',
            rows: [
                [FileText, 'Legal name', p.legal_name],
                [Hash, 'Registration number', p.registration_number],
            ],
        },
    ];
    return (
        <PageSection title="Details" note="Profile, contact and legal information on file">
            <div className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                {p.about && <p className="p-4 text-sm text-muted-foreground sm:p-5">{p.about}</p>}
                {groups.map((group) => (
                    <div key={group.title} className="grid gap-3 p-4 sm:grid-cols-[7rem_minmax(0,1fr)] sm:p-5">
                        <h3 className="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                            {group.title}
                        </h3>
                        <dl className="grid gap-x-6 gap-y-4 sm:grid-cols-2">
                            {group.rows.map(([Icon, label, value]) => (
                                <div key={label} className="flex items-start gap-2.5">
                                    <Icon aria-hidden className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                                    <div className="grid min-w-0 gap-0.5">
                                        <dt className="text-xs text-muted-foreground">{label}</dt>
                                        <dd className="text-sm break-words">
                                            {value || <span className="text-muted-foreground/70">Not set</span>}
                                        </dd>
                                    </div>
                                </div>
                            ))}
                        </dl>
                    </div>
                ))}
            </div>
        </PageSection>
    );
}

const eventLabel = (event: string) => {
    const text = event.replaceAll(/[._]/g, ' ');
    return text.charAt(0).toUpperCase() + text.slice(1);
};

export function PropertyActivity({ activity }: { activity: Activity[] }) {
    return (
        <PageSection title="Recent activity" note="The latest changes recorded for this property">
            {activity.length === 0 ? (
                <EmptyState
                    compact
                    icon={ActivityIcon}
                    title="Nothing recorded yet"
                    description="Changes to this property, such as bookings, settings and staff, will appear here."
                />
            ) : (
                <div className="rounded-xl border bg-card p-4 shadow-xs/5 sm:p-5">
                    <Timeline
                        items={activity.map((row) => ({
                            title: eventLabel(row.event),
                            note: row.causer ?? 'System',
                            at: formatDate(row.at),
                        }))}
                    />
                </div>
            )}
        </PageSection>
    );
}
