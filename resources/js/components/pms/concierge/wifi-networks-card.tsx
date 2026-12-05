import { Form } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type StaffWifiNetwork = {
    id: number;
    ssid: string;
    hasPassword: boolean;
    note: string | null;
    isMain: boolean;
    isActive: boolean;
    updateUrl: string;
    deleteUrl: string;
};

export function WifiNetworksCard({ networks, storeUrl }: { networks: StaffWifiNetwork[]; storeUrl: string }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Wi-Fi networks</CardTitle>
                <CardDescription>
                    Passwords are stored encrypted and shown only on active guest stay pages.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-5">
                {networks.length > 0 && (
                    <ul className="divide-y rounded-md border">
                        {networks.map((net) => (
                            <li key={net.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                                <div className="flex flex-col gap-0.5">
                                    <div className="flex items-center gap-2">
                                        <span className="font-medium">{net.ssid}</span>
                                        {net.isMain && <Badge variant="secondary">Main</Badge>}
                                        {!net.isActive && <Badge variant="outline">Hidden</Badge>}
                                    </div>
                                    <span className="text-xs text-muted-foreground">
                                        {net.hasPassword ? 'Password saved (encrypted)' : 'Open network'}
                                        {net.note ? ` · ${net.note}` : ''}
                                    </span>
                                </div>
                                <Form action={net.deleteUrl} method="delete">
                                    {({ processing }) => (
                                        <Button type="submit" size="sm" variant="destructive" loading={processing}>
                                            Remove
                                        </Button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                )}

                <Form action={storeUrl} method="post" className="grid gap-4 sm:grid-cols-2">
                    {({ processing, errors }) => (
                        <>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="wifi-ssid">Network name (SSID)</Label>
                                <Input id="wifi-ssid" name="ssid" required placeholder="Roommah-Guest-5G" />
                                {errors.ssid && <p className="text-xs text-destructive">{errors.ssid}</p>}
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="wifi-password">Password (optional)</Label>
                                <Input
                                    id="wifi-password"
                                    name="password"
                                    type="password"
                                    placeholder="Leave blank for open Wi-Fi"
                                />
                            </div>
                            <div className="flex flex-col gap-1.5 sm:col-span-2">
                                <Label htmlFor="wifi-note">Location or note (optional)</Label>
                                <Input id="wifi-note" name="note" placeholder="Living room router" />
                            </div>
                            <div className="flex flex-wrap items-center gap-4 sm:col-span-2">
                                <label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        name="is_main"
                                        value="true"
                                        defaultChecked={networks.length === 0}
                                    />
                                    Primary network
                                </label>
                                <label className="flex items-center gap-2 text-sm">
                                    <input type="checkbox" name="is_active" value="true" defaultChecked />
                                    Show to guests
                                </label>
                                <Button type="submit" size="sm" loading={processing}>
                                    Add Wi-Fi
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
