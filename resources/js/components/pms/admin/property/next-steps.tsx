import { Link } from '@inertiajs/react';
import { CheckCheck, CircleAlert, ClipboardCheck, ToggleRight, UserPlus, type LucideIcon } from 'lucide-react';

import { Card } from '@/components/ui/card';
import { buttonVariants } from '@/components/ui/button';
import type { PropertyDetail, Shell } from '@/components/pms/admin/property/types';

const meaning: Record<string, string> = {
    live: 'open for business.',
    onboarding: 'the owner is still setting it up.',
    pending_approval: 'waiting for your approval before it can go live.',
    rejected: 'sent back to the owner for changes.',
    suspended: 'blocked until you reactivate it.',
};

type Step =
    | { icon: LucideIcon; title: string; note: string; href: string; action: string }
    | { icon: LucideIcon; title: string; note: string; href?: undefined; action?: undefined };

export function NextSteps({
    property,
    shell,
    bookingOn,
}: {
    property: PropertyDetail;
    shell: Shell;
    bookingOn: boolean;
}) {
    const base = `/admin/properties/${property.code}`;
    const status = property.status.value;
    const steps: Step[] = [];
    if (shell.can_review) {
        steps.push({
            icon: ClipboardCheck,
            title: 'Review the go-live request',
            note: 'The owner has finished setup. Approve it, or send it back with what to fix.',
            href: `${base}/go-live`,
            action: 'Review',
        });
    }
    if (shell.can_invite_owner) {
        steps.push({
            icon: UserPlus,
            title: 'Invite the owner',
            note: 'Nobody can sign in to run this property yet.',
            href: `${base}/owner-invitations`,
            action: 'Invite owner',
        });
    }
    if (status === 'live' && !bookingOn) {
        steps.push({
            icon: ToggleRight,
            title: 'Online booking is off',
            note: 'Guests cannot book on the public site until you turn it on.',
            href: `${base}/features`,
            action: 'Open features',
        });
    }
    if (status === 'suspended') {
        steps.push({
            icon: CircleAlert,
            title: 'This property is suspended',
            note: 'Staff and guests are blocked. Reactivate it from the Manage menu.',
        });
    }
    return (
        <Card className="min-w-0 rounded-xl">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b px-4 py-3 sm:px-5">
                <h2 className="font-semibold">Next steps</h2>
                <p className="text-sm text-muted-foreground">
                    {property.status.label}: {meaning[status] ?? ''}
                </p>
            </div>
            <div className="grid divide-y">
                {steps.length === 0 && (
                    <p className="flex items-center gap-3 px-4 py-4 text-sm sm:px-5">
                        <CheckCheck aria-hidden className="size-5 shrink-0 text-success" />
                        Everything is in order. Use the Manage tab for settings, access and tools.
                    </p>
                )}
                {steps.map(({ icon: Icon, title, note, href, action }) => (
                    <div key={title} className="flex flex-wrap items-center gap-3 px-4 py-3.5 sm:px-5">
                        <span className="grid size-10 shrink-0 place-items-center rounded-full bg-warning/10 text-warning">
                            <Icon aria-hidden className="size-5" />
                        </span>
                        <div className="grid min-w-0 flex-1 gap-0.5">
                            <h3 className="text-sm font-medium">{title}</h3>
                            <p className="text-sm text-muted-foreground">{note}</p>
                        </div>
                        {href && (
                            <Link href={href} className={buttonVariants({ size: 'lg' }) + ' sm:h-10'}>
                                {action}
                            </Link>
                        )}
                    </div>
                ))}
            </div>
        </Card>
    );
}
