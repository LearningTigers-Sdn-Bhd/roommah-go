import { Form } from '@inertiajs/react';

import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { Button } from '@/components/ui/button';
import type { BadgeData } from '@/types/pms';

export type ChannelProperty = {
    status: BadgeData;
    externalPropertyId: string | null;
    structureSyncedAt: string | null;
    changesSentAt: string | null;
    fullSyncedAt: string | null;
    pausedUntil: string | null;
    lastError: string | null;
    pendingAriCount: number;
};

const when = (value: string | null) =>
    value ? new Date(value).toLocaleString('en-MY', { dateStyle: 'medium', timeStyle: 'short' }) : 'Never';

export function SyncStatusPanel({
    channelProperty: cp,
    canManage,
    admin,
    disabledReason,
    structureSyncUrl,
    fullSyncUrl,
}: {
    channelProperty: ChannelProperty;
    canManage: boolean;
    admin: boolean;
    disabledReason: string | null;
    structureSyncUrl: string;
    fullSyncUrl: string;
}) {
    const paused = cp.pausedUntil && new Date(cp.pausedUntil) > new Date() ? cp.pausedUntil : null;
    const stats: [string, string][] = [['Pending updates', String(cp.pendingAriCount)]];
    if (admin) {
        stats.push(
            ['Structure synced', when(cp.structureSyncedAt)],
            ['Changes sent', when(cp.changesSentAt)],
            ['Full refresh', when(cp.fullSyncedAt)],
        );
    }
    return (
        <section aria-label="Channex sync" className="overflow-hidden rounded-xl border bg-card shadow-xs/5">
            <div className="flex flex-wrap items-center justify-between gap-3 p-4 sm:p-5">
                <div className="grid gap-1">
                    <div className="flex flex-wrap items-center gap-3">
                        <h2 className="font-semibold">Channex sync</h2>
                        <PropertyStatusDot badge={cp.status} pill compact />
                    </div>
                    <p className={'text-sm ' + (cp.lastError ? 'text-destructive' : 'text-muted-foreground')}>
                        {cp.lastError ?? 'Availability, rates and OTA bookings stay in step through Channex.'}
                        {paused && ` Paused until ${when(paused)}.`}
                    </p>
                </div>
                {canManage && (
                    <div className="flex flex-wrap gap-2">
                        <Form action={structureSyncUrl} method="post">
                            {({ processing }) => (
                                <Button
                                    type="submit"
                                    size="lg"
                                    className="sm:h-10"
                                    disabled={Boolean(disabledReason)}
                                    title={disabledReason ?? undefined}
                                    loading={processing}
                                >
                                    Sync structure
                                </Button>
                            )}
                        </Form>
                        <Form action={fullSyncUrl} method="post">
                            {({ processing }) => (
                                <Button
                                    type="submit"
                                    size="lg"
                                    variant="outline"
                                    className="sm:h-10"
                                    disabled={Boolean(disabledReason) || (admin && !cp.externalPropertyId)}
                                    title={disabledReason ?? undefined}
                                    loading={processing}
                                >
                                    Full ARI refresh
                                </Button>
                            )}
                        </Form>
                    </div>
                )}
            </div>
            <dl className="grid grid-cols-2 divide-x border-t bg-muted/20 xl:grid-cols-4 [&>*]:px-4 [&>*]:py-3 sm:[&>*]:px-5">
                {stats.map(([label, value]) => (
                    <div key={label} className="grid gap-0.5">
                        <dt className="text-xs font-medium text-muted-foreground">{label}</dt>
                        <dd className="text-sm font-medium tabular-nums">{value}</dd>
                    </div>
                ))}
            </dl>
        </section>
    );
}
