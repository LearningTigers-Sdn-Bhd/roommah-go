import { Form, Head, Link, usePage } from '@inertiajs/react';

import { AdminPropertyTabs } from '@/components/pms/admin/property-tabs';
import { ChannexRoomMappings, type RoomMapping } from '@/components/pms/channels/channex-room-mappings';
import type { OTAMapping } from '@/components/pms/channels/channel-mapping-form';

import {
    ChannelConnectionsCard,
    type ChannelConnectionRow,
    type OTAOption,
} from '@/components/pms/channels/channel-connections-card';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    channexConfigured: boolean;
    canManage: boolean;
    channelProperty: {
        status: BadgeData;
        externalPropertyId: string | null;
        structureSyncedAt: string | null;
        changesSentAt: string | null;
        fullSyncedAt: string | null;
        pausedUntil: string | null;
        lastError: string | null;
        pendingAriCount: number;
    };
    connections: ChannelConnectionRow[];
    otaOptions: OTAOption[];
    revisions: {
        id: number;
        externalBookingId: string;
        revisionId: string;
        kind: string;
        acknowledgedAt: string | null;
        stayUrl: string;
        error: string | null;
        retryUrl: string;
    }[];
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
    roomMappings,
    otaMappings,
}: Props) {
    const error = usePage().props.errors.channex;
    const disabledReason = channexConfigured ? null : 'Channel manager is off: Channex keys are not set.';

    const title = propertyName ? `${propertyName} · Channels` : 'Channel manager';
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
            {adminCode && <AdminPropertyTabs code={adminCode} channels current="channels" />}
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
            {disabledReason && (
                <div
                    role="alert"
                    className="rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm text-foreground"
                >
                    {disabledReason}
                </div>
            )}

            <Card>
                <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3">
                    <div>
                        <div className="flex items-center gap-2">
                            <CardTitle>Channex sync status</CardTitle>
                            <StatusBadge badge={channelProperty.status} />
                        </div>
                        <CardDescription className="tabular-nums">
                            Pending ARI updates: {channelProperty.pendingAriCount}
                            {channelProperty.lastError ? ` · ${channelProperty.lastError}` : ''}
                        </CardDescription>
                        {adminCode && (
                            <CardDescription className="flex flex-wrap gap-x-3 tabular-nums">
                                {channelProperty.structureSyncedAt && (
                                    <span>
                                        Structure synced {new Date(channelProperty.structureSyncedAt).toLocaleString()}
                                    </span>
                                )}
                                {channelProperty.changesSentAt && (
                                    <span>Changes sent {new Date(channelProperty.changesSentAt).toLocaleString()}</span>
                                )}
                                {channelProperty.fullSyncedAt && (
                                    <span>Full refresh {new Date(channelProperty.fullSyncedAt).toLocaleString()}</span>
                                )}
                                {channelProperty.pausedUntil && new Date(channelProperty.pausedUntil) > new Date() && (
                                    <span>Paused until {new Date(channelProperty.pausedUntil).toLocaleString()}</span>
                                )}
                            </CardDescription>
                        )}
                    </div>
                    {canManage && (
                        <div className="flex flex-wrap gap-2">
                            <Form action={structureSyncUrl} method="post">
                                {({ processing }) => (
                                    <Button
                                        type="submit"
                                        size="sm"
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
                                        size="sm"
                                        variant="outline"
                                        disabled={
                                            Boolean(disabledReason) ||
                                            (Boolean(adminCode) && !channelProperty.externalPropertyId)
                                        }
                                        title={disabledReason ?? undefined}
                                        loading={processing}
                                    >
                                        Full ARI refresh
                                    </Button>
                                )}
                            </Form>
                        </div>
                    )}
                </CardHeader>
            </Card>

            {alerts.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Open alerts ({alerts.length})</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {alerts.map((alert) => (
                            <div
                                key={alert.id}
                                className="flex items-center justify-between gap-3 rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-sm"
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
                            </div>
                        ))}
                    </CardContent>
                </Card>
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

            <Card>
                <CardHeader>
                    <CardTitle>Recent OTA booking revisions</CardTitle>
                </CardHeader>
                <CardContent>
                    {revisions.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No booking revisions received yet.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Booking</TableHead>
                                    <TableHead>Kind</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Action</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {revisions.map((rev) => (
                                    <TableRow key={rev.id}>
                                        <TableCell className="font-mono text-xs">{rev.externalBookingId}</TableCell>
                                        <TableCell>{rev.kind}</TableCell>
                                        <TableCell className="text-xs">
                                            {rev.error
                                                ? rev.error
                                                : rev.acknowledgedAt
                                                  ? 'Saved & acknowledged'
                                                  : 'Pending'}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {rev.stayUrl && !adminCode ? (
                                                <Link
                                                    href={rev.stayUrl}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    View stay
                                                </Link>
                                            ) : canManage && !rev.stayUrl ? (
                                                <Form action={rev.retryUrl} method="post">
                                                    {({ processing }) => (
                                                        <Button type="submit" size="sm" loading={processing}>
                                                            Retry
                                                        </Button>
                                                    )}
                                                </Form>
                                            ) : null}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
