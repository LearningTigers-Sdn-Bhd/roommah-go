import { Form, Head } from '@inertiajs/react';

import {
    DoorLockConnectionCard,
    type DoorLockConnectionData,
} from '@/components/pms/door-locks/door-lock-connection-card';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData, EnumOption } from '@/types/pms';

type Props = {
    ttlockConfigured: boolean;
    canManage: boolean;
    connection: DoorLockConnectionData | null;
    locks: {
        id: number;
        name: string;
        unitId: number | null;
        unitName: string;
        batteryPercent: number | null;
        hasGateway: boolean;
        linkUrl: string;
        unlockUrl: string;
    }[];
    units: EnumOption[];
    passcodes: {
        id: number;
        label: string;
        lockName: string;
        stayRef: string;
        status: BadgeData;
        error: string | null;
        revokeUrl: string;
        retryUrl: string;
    }[];
    modeOptions: EnumOption[];
    timingOptions: EnumOption[];
    connectionUrl: string;
    syncUrl: string;
};

export default function DoorLocks({
    ttlockConfigured,
    canManage,
    connection,
    locks,
    units,
    passcodes,
    modeOptions,
    timingOptions,
    connectionUrl,
    syncUrl,
}: Props) {
    const disabledReason = ttlockConfigured ? null : 'Door locks are off: TTLock keys are not set.';
    const unitItems = [{ value: '', label: 'Unlinked' }, ...units];

    return (
        <AppLayout
            title="Door locks"
            actions={
                canManage ? (
                    <Form action={syncUrl} method="post">
                        {({ processing }) => (
                            <Button
                                type="submit"
                                size="sm"
                                disabled={Boolean(disabledReason) || !connection}
                                title={disabledReason ?? undefined}
                                loading={processing}
                            >
                                Sync locks
                            </Button>
                        )}
                    </Form>
                ) : undefined
            }
        >
            <Head title="Door locks" />
            {disabledReason && (
                <div
                    role="alert"
                    className="rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm text-foreground"
                >
                    {disabledReason}
                </div>
            )}

            <DoorLockConnectionCard
                connection={connection}
                modeOptions={modeOptions}
                timingOptions={timingOptions}
                connectionUrl={connectionUrl}
                canManage={canManage}
                disabledReason={disabledReason}
            />

            <Card>
                <CardHeader>
                    <CardTitle>Locks ({locks.length})</CardTitle>
                    <CardDescription>Link each TTLock smart lock to one unit.</CardDescription>
                </CardHeader>
                <CardContent>
                    {locks.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No locks synced yet.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Lock</TableHead>
                                    <TableHead>Gateway</TableHead>
                                    <TableHead>Battery</TableHead>
                                    <TableHead>Linked unit</TableHead>
                                    <TableHead className="text-right">Action</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {locks.map((lock) => (
                                    <TableRow key={lock.id}>
                                        <TableCell className="font-medium">{lock.name}</TableCell>
                                        <TableCell>{lock.hasGateway ? 'Connected' : 'None'}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {lock.batteryPercent !== null ? `${lock.batteryPercent}%` : '—'}
                                        </TableCell>
                                        <TableCell>
                                            {canManage ? (
                                                <Form
                                                    action={lock.linkUrl}
                                                    method="put"
                                                    className="flex items-center gap-2"
                                                >
                                                    {({ processing }) => (
                                                        <>
                                                            <Select
                                                                name="unit_id"
                                                                items={unitItems}
                                                                defaultValue={lock.unitId ? String(lock.unitId) : ''}
                                                            >
                                                                <SelectTrigger className="w-40">
                                                                    <SelectValue />
                                                                </SelectTrigger>
                                                                <SelectPopup>
                                                                    {unitItems.map((u) => (
                                                                        <SelectItem key={u.value} value={u.value}>
                                                                            {u.label}
                                                                        </SelectItem>
                                                                    ))}
                                                                </SelectPopup>
                                                            </Select>
                                                            <Button
                                                                type="submit"
                                                                size="sm"
                                                                variant="outline"
                                                                loading={processing}
                                                            >
                                                                Save
                                                            </Button>
                                                        </>
                                                    )}
                                                </Form>
                                            ) : (
                                                lock.unitName || 'Unlinked'
                                            )}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {canManage && lock.hasGateway && (
                                                <Form action={lock.unlockUrl} method="post">
                                                    {({ processing }) => (
                                                        <Button
                                                            type="submit"
                                                            size="sm"
                                                            variant="outline"
                                                            disabled={Boolean(disabledReason)}
                                                            title={disabledReason ?? undefined}
                                                            loading={processing}
                                                        >
                                                            Unlock
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Recent passcodes</CardTitle>
                </CardHeader>
                <CardContent>
                    {passcodes.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No passcodes issued yet.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>For</TableHead>
                                    <TableHead>Lock</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Action</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {passcodes.map((p) => (
                                    <TableRow key={p.id}>
                                        <TableCell>{p.stayRef || p.label}</TableCell>
                                        <TableCell>{p.lockName}</TableCell>
                                        <TableCell>
                                            <div className="flex flex-col gap-0.5">
                                                <StatusBadge badge={p.status} />
                                                {p.error && <span className="text-xs text-destructive">{p.error}</span>}
                                            </div>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {canManage && p.status.value === 'failed' && (
                                                <Form action={p.retryUrl} method="post">
                                                    {({ processing }) => (
                                                        <Button type="submit" size="sm" loading={processing}>
                                                            Retry
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
                                            {canManage && p.status.value === 'active' && (
                                                <Form action={p.revokeUrl} method="post">
                                                    {({ processing }) => (
                                                        <Button
                                                            type="submit"
                                                            size="sm"
                                                            variant="outline"
                                                            loading={processing}
                                                        >
                                                            Revoke
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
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
