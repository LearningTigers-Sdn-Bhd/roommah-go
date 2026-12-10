import { Link } from '@inertiajs/react';
import { ArrowLeftRight, ArrowRight, Code2, Globe, type LucideIcon } from 'lucide-react';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/pms/confirm-dialog';
import { FeatureSwitch } from '@/components/pms/admin/property/feature-switch';
import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import type { BadgeData } from '@/types/pms';

export type AiScopeRow = {
    scope: string;
    label: string;
    description: string;
    kind: string;
    allowed: boolean;
    enabled: boolean;
    adminOnly: boolean;
    updateUrl: string;
};

export type AiAssistantAdmin = {
    keyStatus: BadgeData;
    scopes: AiScopeRow[];
    chatApiOn: boolean;
    chatApiConnections: number;
    chatApiUrl: string;
};

function ChildRow({ children }: { children: React.ReactNode }) {
    return <div className="flex">{children}</div>;
}

export function DoorLockChildren({ code, ttlock, elock }: { code: string; ttlock: boolean; elock: boolean }) {
    const action = `/admin/properties/${code}/door-lock-providers`;
    return (
        <>
            <ChildRow>
                <FeatureSwitch
                    action={action}
                    field="ttlock"
                    on={ttlock}
                    data={{ elock }}
                    errorKey="providers"
                    label={`${ttlock ? 'Turn off' : 'Turn on'} TTLock`}
                >
                    <h3 className="text-sm font-medium">TTLock</h3>
                    <p className="text-sm text-muted-foreground">PINs and cards from the TTLock cloud.</p>
                </FeatureSwitch>
            </ChildRow>
            <ChildRow>
                <FeatureSwitch
                    action={action}
                    field="elock"
                    on={elock}
                    data={{ ttlock }}
                    errorKey="providers"
                    label={`${elock ? 'Turn off' : 'Turn on'} eLock`}
                >
                    <h3 className="text-sm font-medium">eLock</h3>
                    <p className="text-sm text-muted-foreground">Key cards written at the front desk with Keyport.</p>
                </FeatureSwitch>
            </ChildRow>
        </>
    );
}

function ModeCard({
    caption,
    option,
    highlight,
}: {
    caption: string;
    option: { label: string; note: string; icon: LucideIcon };
    highlight?: boolean;
}) {
    const Icon = option.icon;
    return (
        <div
            className={
                'grid gap-1.5 rounded-xl border p-3 ' + (highlight ? 'border-primary/40 bg-primary/5' : 'bg-muted/40')
            }
        >
            <span className="text-[11px] font-semibold tracking-wider text-muted-foreground uppercase">{caption}</span>
            <span className={'flex items-center gap-2 font-medium ' + (highlight ? 'text-primary' : '')}>
                <Icon aria-hidden className="size-4 shrink-0" />
                {option.label}
            </span>
            <span className="text-xs text-muted-foreground">{option.note}</span>
        </div>
    );
}

export function BookingModeChild({ code, mode }: { code: string; mode: 'microsite' | 'api' }) {
    const [target, setTarget] = useState<'microsite' | 'api' | null>(null);
    const options = [
        { value: 'microsite', label: 'Booking site', note: 'A site run by the platform', icon: Globe },
        { value: 'api', label: 'API only', note: "The owner's own website", icon: Code2 },
    ] as const;
    const now = options.find((option) => option.value === mode) ?? options[0];
    const next = options.find((option) => option.value === (target ?? (mode === 'api' ? 'microsite' : 'api'))) ?? now;
    return (
        <ChildRow>
            <div className="grid min-w-0 flex-1 gap-2">
                <h3 className="text-sm font-medium">Booking mode</h3>
                <div role="radiogroup" aria-label="Booking mode" className="grid gap-2 sm:grid-cols-2">
                    {options.map(({ value, label, note, icon: Icon }) => (
                        <button
                            key={value}
                            type="button"
                            role="radio"
                            aria-checked={mode === value}
                            onClick={() => mode !== value && setTarget(value)}
                            className="flex items-center gap-2.5 rounded-lg border p-2.5 text-left text-sm transition-colors hover:bg-muted aria-checked:border-primary aria-checked:bg-primary/5"
                        >
                            <Icon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                            <span className="grid">
                                <span className="font-medium">{label}</span>
                                <span className="text-xs text-muted-foreground">{note}</span>
                            </span>
                        </button>
                    ))}
                </div>
            </div>
            <ConfirmDialog
                open={target !== null}
                onOpenChange={(open) => !open && setTarget(null)}
                icon={ArrowLeftRight}
                title={`Switch to ${next.label}?`}
                description="The booking site goes offline while the mode changes. Existing bookings are not affected."
                action={`/admin/properties/${code}/booking-engine-mode`}
                method="put"
                data={{ mode: next.value }}
                confirmLabel="Switch mode"
                onSuccess={() => setTarget(null)}
            >
                <div className="grid grid-cols-[1fr_auto_1fr] items-stretch gap-2 text-left">
                    <ModeCard caption="Now" option={now} />
                    <ArrowRight aria-hidden className="size-4 self-center text-muted-foreground" />
                    <ModeCard caption="After" option={next} highlight />
                </div>
            </ConfirmDialog>
        </ChildRow>
    );
}

export function AiChildren({ ai }: { ai: AiAssistantAdmin }) {
    const groups = [
        { title: 'Places', note: 'Where the assistant can talk to people', kind: 'place' },
        { title: 'Capabilities', note: 'What the assistant is allowed to do', kind: 'capability' },
    ];
    return (
        <>
            <div className="flex items-center justify-between gap-3 text-sm">
                <span className="text-muted-foreground">
                    The property adds its own OpenAI key and pays OpenAI directly.
                </span>
                <span className="flex items-center gap-2">
                    OpenAI key <StatusBadge badge={ai.keyStatus} />
                </span>
            </div>
            {groups.map((group) => {
                const rows = ai.scopes.filter((row) => row.kind === group.kind);
                if (rows.length === 0) return null;
                return (
                    <section key={group.kind} aria-label={group.title} className="grid gap-3">
                        <div>
                            <h3 className="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                                {group.title}
                            </h3>
                            <p className="text-xs text-muted-foreground">{group.note}</p>
                        </div>
                        {rows.map((row) => (
                            <ChildRow key={row.scope}>
                                <FeatureSwitch
                                    action={row.updateUrl}
                                    field="allowed"
                                    on={row.allowed}
                                    label={`${row.allowed ? 'Stop' : 'Allow'} ${row.label}`}
                                >
                                    <h4 className="text-sm font-medium">{row.label}</h4>
                                    <p className="text-sm text-muted-foreground">{row.description}</p>
                                    {row.adminOnly && row.allowed && (
                                        <Link
                                            href={ai.chatApiUrl}
                                            className={buttonVariants({ size: 'sm', variant: 'outline' }) + ' w-fit'}
                                        >
                                            Manage ({ai.chatApiConnections} active)
                                        </Link>
                                    )}
                                </FeatureSwitch>
                            </ChildRow>
                        ))}
                    </section>
                );
            })}
        </>
    );
}
