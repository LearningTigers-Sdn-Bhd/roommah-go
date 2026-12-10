import { Link } from '@inertiajs/react';
import { Building2, Coins, Handshake, Hash, UserPlus, Users, type LucideIcon } from 'lucide-react';

import { formatDate, type Owner, type PropertyDetail, type Shell } from '@/components/pms/admin/property/types';
import { EmptyState } from '@/components/pms/empty-state';
import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { PageSection } from '@/components/pms/page-section';
import { Timeline } from '@/components/pms/timeline';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';

const initials = (name: string) =>
    name
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => word[0].toUpperCase())
        .join('');

export function PropertyOwners({ owners, code, canInvite }: { owners: Owner[]; code: string; canInvite: boolean }) {
    const invite = (
        <Link
            href={`/admin/properties/${code}/owner-invitations`}
            className={
                buttonVariants({ variant: canInvite && owners.length === 0 ? 'default' : 'outline', size: 'lg' }) +
                ' sm:h-10'
            }
        >
            <UserPlus /> Invite owner
        </Link>
    );
    return (
        <PageSection title="Owners" note="People who run this property">
            {owners.length === 0 ? (
                <EmptyState
                    compact
                    icon={Users}
                    title="No owner yet"
                    description="Nobody can sign in to run this property until an owner joins."
                >
                    {canInvite && invite}
                </EmptyState>
            ) : (
                <div className="grid gap-4 rounded-xl border bg-card p-4 shadow-xs/5">
                    <ul className="grid gap-3">
                        {owners.map((owner) => (
                            <li key={owner.email} className="flex items-center gap-3">
                                <span
                                    aria-hidden
                                    className="grid size-10 shrink-0 place-items-center rounded-full bg-primary/10 text-sm font-semibold text-primary"
                                >
                                    {initials(owner.name)}
                                </span>
                                <span className="grid min-w-0 flex-1">
                                    <span className="truncate text-sm font-medium">{owner.name}</span>
                                    <span className="truncate text-xs text-muted-foreground">{owner.email}</span>
                                </span>
                                {!owner.active && <Badge variant="secondary">Deactivated</Badge>}
                            </li>
                        ))}
                    </ul>
                    {canInvite && invite}
                </div>
            )}
        </PageSection>
    );
}

export function PropertyLifecycle({ property: p }: { property: PropertyDetail }) {
    const steps: [string, string | null, string?][] = [
        ['Created', p.created_at],
        ['Onboarding started', p.onboarding_started_at],
        ['Went live', p.went_live_at],
        ['Suspended', p.suspended_at, p.suspended_from ? `Was ${p.suspended_from}` : undefined],
    ];
    return (
        <PageSection title="Lifecycle" note="Key dates for this property">
            <div className="rounded-xl border bg-card p-4 shadow-xs/5 sm:p-5">
                <Timeline
                    items={steps
                        .filter(([, at]) => at)
                        .map(([title, at, note]) => ({ title, note, at: formatDate(at) }))}
                />
            </div>
        </PageSection>
    );
}

export function PropertySummary({ shell, property: p }: { shell: Shell; property: PropertyDetail }) {
    const rows: [LucideIcon, string, React.ReactNode][] = [
        [
            Hash,
            'Code',
            <span key="code" className="font-mono">
                {p.code}
            </span>,
        ],
        [Handshake, 'Partner', shell.partner ?? 'Direct'],
        [Building2, 'Type', p.type || 'Not set'],
        [Coins, 'Currency', p.currency],
    ];
    return (
        <PageSection title="Summary" note="The key facts at a glance">
            <dl className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                <div className="flex items-center justify-between gap-3 px-4 py-3 text-sm">
                    <dt className="text-muted-foreground">Status</dt>
                    <dd>
                        <PropertyStatusDot badge={shell.status} pill compact />
                    </dd>
                </div>
                {rows.map(([Icon, label, value]) => (
                    <div key={label} className="flex items-center justify-between gap-3 px-4 py-3 text-sm">
                        <dt className="flex items-center gap-2 text-muted-foreground">
                            <Icon aria-hidden className="size-4" />
                            {label}
                        </dt>
                        <dd className="font-medium">{value}</dd>
                    </div>
                ))}
            </dl>
        </PageSection>
    );
}
