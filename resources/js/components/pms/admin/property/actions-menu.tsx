import { Menu } from '@base-ui/react/menu';
import { Link } from '@inertiajs/react';
import {
    ChevronDown,
    Handshake,
    LifeBuoy,
    Power,
    PowerOff,
    SlidersHorizontal,
    UserPlus,
    type LucideIcon,
} from 'lucide-react';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/pms/confirm-dialog';
import { Button } from '@/components/ui/button';
import { SupportAccessDialog } from '@/components/pms/admin/property/support-access-dialog';
import type { Shell } from '@/components/pms/admin/property/types';

const itemClass =
    'flex cursor-pointer items-start gap-3 rounded-lg p-2.5 text-left outline-none data-highlighted:bg-muted';

function Item({
    icon: Icon,
    title,
    note,
    tone,
}: {
    icon: LucideIcon;
    title: string;
    note: string;
    tone?: 'danger' | 'success';
}) {
    const chip =
        tone === 'danger'
            ? 'bg-destructive/10 text-destructive'
            : tone === 'success'
              ? 'bg-success/10 text-success'
              : 'bg-primary/10 text-primary';
    return (
        <>
            <span className={'grid size-9 shrink-0 place-items-center rounded-lg ' + chip}>
                <Icon aria-hidden className="size-4.5" />
            </span>
            <span className="grid gap-0.5">
                <span className={'text-sm font-medium ' + (tone === 'danger' ? 'text-destructive-foreground' : '')}>
                    {title}
                </span>
                <span className="text-xs text-muted-foreground">{note}</span>
            </span>
        </>
    );
}

export function PropertyActionsMenu({ shell }: { shell: Shell }) {
    const [confirming, setConfirming] = useState(false);
    const [supporting, setSupporting] = useState(false);
    const base = `/admin/properties/${shell.code}`;
    const links: [string, string, string, LucideIcon, boolean][] = [
        [
            'Invite owner',
            'Send the owner a sign-up link',
            `${base}/owner-invitations`,
            UserPlus,
            shell.can_invite_owner,
        ],
    ];
    return (
        <>
            <Menu.Root>
                <Menu.Trigger
                    aria-label={`Manage ${shell.name}`}
                    render={
                        <Button
                            size="lg"
                            className="sm:h-10 data-pressed:bg-primary hover:data-pressed:bg-primary/90 data-pressed:inset-shadow-[0_1px_--theme(--color-white/16%)]! data-pressed:shadow-xs!"
                        />
                    }
                >
                    <SlidersHorizontal aria-hidden />
                    Manage
                    <ChevronDown aria-hidden className="transition-transform in-data-popup-open:rotate-180" />
                </Menu.Trigger>
                <Menu.Portal>
                    <Menu.Positioner align="end" sideOffset={8} className="z-50">
                        <Menu.Popup className="w-80 origin-top-right rounded-2xl border bg-popover p-1.5 text-popover-foreground shadow-xl transition-[opacity,scale] duration-150 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0">
                            {links
                                .filter(([, , , , show]) => show)
                                .map(([title, note, href, icon]) => (
                                    <Menu.Item key={href} render={<Link href={href} />} className={itemClass}>
                                        <Item icon={icon} title={title} note={note} />
                                    </Menu.Item>
                                ))}
                            {!shell.suspended && (
                                <Menu.Item onClick={() => setSupporting(true)} className={itemClass}>
                                    <Item
                                        icon={LifeBuoy}
                                        title="Support access"
                                        note="Sign in as staff to help, with a reason"
                                    />
                                </Menu.Item>
                            )}
                            <Menu.Item render={<Link href={`${base}/partner`} />} className={itemClass}>
                                <Item
                                    icon={Handshake}
                                    title="Move to partner"
                                    note="Change who manages this property"
                                />
                            </Menu.Item>
                            <Menu.Separator className="my-1.5 h-px bg-border" />
                            {shell.suspended ? (
                                <Menu.Item
                                    render={<Link href={`${base}/suspensions`} method="delete" as="button" />}
                                    className={itemClass + ' w-full'}
                                >
                                    <Item
                                        icon={Power}
                                        tone="success"
                                        title="Reactivate property"
                                        note="Let staff and guests back in"
                                    />
                                </Menu.Item>
                            ) : (
                                <Menu.Item onClick={() => setConfirming(true)} className={itemClass}>
                                    <Item
                                        icon={PowerOff}
                                        tone="danger"
                                        title="Suspend property"
                                        note="Block staff and guests until reactivated"
                                    />
                                </Menu.Item>
                            )}
                        </Menu.Popup>
                    </Menu.Positioner>
                </Menu.Portal>
            </Menu.Root>
            <SupportAccessDialog shell={shell} open={supporting} onOpenChange={setSupporting} />
            <ConfirmDialog
                open={confirming}
                onOpenChange={setConfirming}
                icon={PowerOff}
                tone="danger"
                title={`Suspend ${shell.name}?`}
                description="Staff lose access and guests cannot book until you reactivate it. The earlier status is kept."
                action={`${base}/suspensions`}
                method="post"
                confirmLabel="Suspend"
                destructive
            />
        </>
    );
}
