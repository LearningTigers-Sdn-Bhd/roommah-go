import { Form } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export type TrustedDevice = {
    id: number;
    deviceName: string;
    lastUsedAt: string;
    expiresAt: string;
    current: boolean;
};

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

export function TrustedDevicesCard({ devices }: { devices: TrustedDevice[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Trusted devices</CardTitle>
                <CardDescription>
                    Browsers that skip the new-device email code for up to 90 days. Forget a device to require a fresh
                    code next time it signs in.
                </CardDescription>
            </CardHeader>
            <CardContent>
                {devices.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No trusted devices yet.</p>
                ) : (
                    <ul className="flex flex-col divide-y text-sm">
                        {devices.map((device) => (
                            <li key={device.id} className="flex items-center justify-between gap-3 py-2">
                                <div className="flex flex-col">
                                    <span className="flex items-center gap-2 font-medium">
                                        {device.deviceName}
                                        {device.current && <Badge variant="secondary">This device</Badge>}
                                    </span>
                                    <span className="text-muted-foreground">
                                        Last used {when(device.lastUsedAt)} · expires {when(device.expiresAt)}
                                    </span>
                                </div>
                                <Form action={`/account/trusted-devices/${device.id}`} method="delete">
                                    {({ processing }) => (
                                        <Button type="submit" size="sm" variant="outline" loading={processing}>
                                            Forget
                                        </Button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
}
