import { Form, Head, Link, usePage } from '@inertiajs/react';

import { PropertyShell } from '@/components/pms/admin/property/shell';
import type { Shell } from '@/components/pms/admin/property/types';
import { RevisionsTable, type Revision } from '@/components/pms/channels/revisions-table';
import { SyncStatusPanel, type ChannelProperty } from '@/components/pms/channels/sync-status-panel';
import { ChannexRoomMappings, type RoomMapping } from '@/components/pms/channels/channex-room-mappings';
import type { OTAMapping } from '@/components/pms/channels/channel-mapping-form';

import {
    ChannelConnectionsCard,
    type ChannelConnectionRow,
    type OTAOption,
} from '@/components/pms/channels/channel-connections-card';
import { Button, buttonVariants } from '@/components/ui/button';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    channexConfigured: boolean;
    canManage: boolean;
    channelProperty: ChannelProperty;
    connections: ChannelConnectionRow[];
    otaOptions: OTAOption[];
    revisions: Revision[];
    alerts: {
        id: number;
        label: string;
        externalBookingId: string | null;
        resolveUrl: string;
    }[];
    structureSyncUrl: string;
    fullSyncUrl: string;
    connectUrl: string;
    certificationUrl?: string;
    adminCode?: string;
    propertyName?: string;
    shell?: Shell;
    roomMappings?: RoomMapping[];
    otaMappings: OTAMapping[];
};

export default function Channels({
    channexConfigured,
    canManage,
    channelProperty,
    connections,
    otaOptions,
    revisions,
    alerts,
    structureSyncUrl,
    fullSyncUrl,
    connectUrl,
    certificationUrl,
    adminCode,
    propertyName,
    shell,
    roomMappings,
    otaMappings,
}: Props) {
    const error = usePage().props.errors.channex;
    const disabledReason = channexConfigured ? null : 'Channel manager is off: Channex keys are not set.';

    const title = propertyName ? `${propertyName} · Channels` : 'Channel manager';
    const body = (
        <>
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
            {disabledReason && (
                <div
                    role="alert"
                    className="rounded-xl border border-warning/40 bg-warning/10 px-4 py-3 text-sm text-foreground"
                >
                    {disabledReason}
                </div>
            )}
            <SyncStatusPanel
                channelProperty={channelProperty}
                canManage={canManage}
                admin={Boolean(adminCode)}
                disabledReason={disabledReason}
                structureSyncUrl={structureSyncUrl}
                fullSyncUrl={fullSyncUrl}
            />
            {alerts.length > 0 && (
                <section
                    aria-label="Open alerts"
                    className="overflow-hidden rounded-xl border border-warning/40 bg-warning/5"
                >
                    <h2 className="border-b border-warning/30 px-4 py-3 font-semibold sm:px-5">
                        Open alerts ({alerts.length})
                    </h2>
                    <ul className="divide-y divide-warning/20">
                        {alerts.map((alert) => (
                            <li
                                key={alert.id}
                                className="flex items-center justify-between gap-3 px-4 py-3 text-sm sm:px-5"
                            >
                                <span>
                                    {alert.label}
                                    {alert.externalBookingId ? ` · Booking ${alert.externalBookingId}` : ''}
                                </span>
                                {canManage && (
                                    <Form action={alert.resolveUrl} method="post">
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="outline" loading={processing}>
                                                Resolve
                                            </Button>
                                        )}
                                    </Form>
                                )}
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            <ChannelConnectionsCard
                connections={connections}
                otaOptions={otaOptions}
                connectUrl={connectUrl}
                canManage={canManage}
                disabledReason={
                    disabledReason ??
                    (adminCode && !channelProperty.externalPropertyId ? 'Sync the property to Channex first.' : null)
                }
                roomMappings={roomMappings}
                otaMappings={otaMappings}
            />
            {roomMappings && <ChannexRoomMappings rooms={roomMappings} />}
            <RevisionsTable revisions={revisions} admin={Boolean(adminCode)} canManage={canManage} />
        </>
    );
    if (shell) {
        return (
            <PropertyShell shell={shell} tab="channels">
                {body}
            </PropertyShell>
        );
    }
    return (
        <AppLayout
            title={title}
            actions={
                certificationUrl && (
                    <Link href={certificationUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Certification checklist
                    </Link>
                )
            }
        >
            <Head title={title} />
            {body}
        </AppLayout>
    );
}
