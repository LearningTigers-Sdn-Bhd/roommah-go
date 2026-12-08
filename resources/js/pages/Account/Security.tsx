import { Form, Head, usePage } from '@inertiajs/react';

import { type SignInSession, SignInSessionsCard } from '@/components/pms/account/sign-in-sessions-card';
import { type TrustedDevice, TrustedDevicesCard } from '@/components/pms/account/trusted-devices-card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import { OwnerLayout } from '@/layouts/owner-layout';
import { PortalLayout } from '@/layouts/portal-layout';
import type { AuthShared } from '@/types/pms';

interface SecurityProps {
    twoFactorEnabled: boolean;
    twoFactorPending: boolean;
    setupKey?: string;
    qrCodeDataUrl?: string;
    recoveryCodes?: string[];
    sessions: SignInSession[];
    trustedDevices: TrustedDevice[];
}

export default function Security({
    twoFactorEnabled,
    twoFactorPending,
    setupKey,
    qrCodeDataUrl,
    recoveryCodes,
    sessions,
    trustedDevices,
}: SecurityProps) {
    const page = usePage<{ auth?: AuthShared }>();
    const user = page.props.auth?.user;
    const Shell = user?.isCompanyUser ? PortalLayout : user?.isUnitOwner ? OwnerLayout : AppLayout;
    return (
        <Shell title="Account security">
            <Head title="Account security" />
            <div className="flex max-w-xl flex-col gap-6">
                <Card>
                    <CardHeader className="flex flex-row items-start justify-between gap-4">
                        <div className="flex flex-col gap-1">
                            <CardTitle>Two-factor authentication</CardTitle>
                            <CardDescription>
                                Protect your account with a 6-digit code from an authenticator app.
                            </CardDescription>
                        </div>
                        <Badge variant={twoFactorEnabled ? 'success' : 'secondary'}>
                            {twoFactorEnabled ? 'Enabled' : twoFactorPending ? 'Pending' : 'Off'}
                        </Badge>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-6">
                        {!twoFactorEnabled && !twoFactorPending && (
                            <Form action="/account/two-factor" method="post" className="flex flex-col gap-4">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="enable-password">Confirm your password</Label>
                                            <Input
                                                id="enable-password"
                                                name="password"
                                                type="password"
                                                required
                                                autoComplete="current-password"
                                            />
                                            {errors.password && (
                                                <p className="text-sm text-destructive-foreground">{errors.password}</p>
                                            )}
                                        </div>
                                        <div className="flex justify-end">
                                            <Button type="submit" loading={processing}>
                                                Enable two-factor
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        )}

                        {twoFactorPending && qrCodeDataUrl && setupKey && (
                            <div className="flex flex-col gap-4">
                                <div className="flex flex-col items-center gap-3 rounded-lg border bg-muted/40 p-4">
                                    <img
                                        src={qrCodeDataUrl}
                                        alt="Authenticator QR code"
                                        className="size-48 rounded-md bg-white p-2"
                                    />
                                    <div className="text-center">
                                        <p className="text-xs text-muted-foreground">Setup key</p>
                                        <p className="font-mono text-sm font-medium tracking-wider">{setupKey}</p>
                                    </div>
                                </div>
                                <Form
                                    action="/account/two-factor/confirm"
                                    method="post"
                                    className="flex flex-col gap-4"
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <div className="flex flex-col gap-1.5">
                                                <Label htmlFor="confirm-code">Enter 6-digit code to confirm</Label>
                                                <Input
                                                    id="confirm-code"
                                                    name="code"
                                                    type="text"
                                                    inputMode="numeric"
                                                    maxLength={6}
                                                    required
                                                    placeholder="123456"
                                                    className="font-mono tabular-nums tracking-widest"
                                                />
                                                {errors.code && (
                                                    <p className="text-sm text-destructive-foreground">{errors.code}</p>
                                                )}
                                            </div>
                                            <div className="flex justify-end">
                                                <Button type="submit" loading={processing}>
                                                    Confirm and activate
                                                </Button>
                                            </div>
                                        </>
                                    )}
                                </Form>
                            </div>
                        )}

                        {recoveryCodes && recoveryCodes.length > 0 && (
                            <div className="flex flex-col gap-2 rounded-lg border bg-muted/40 p-4">
                                <p className="text-sm font-medium">Save these recovery codes</p>
                                <p className="text-xs text-muted-foreground">
                                    Each code works once. They are only shown now.
                                </p>
                                <div className="grid grid-cols-2 gap-2 pt-2 font-mono text-sm">
                                    {recoveryCodes.map((code) => (
                                        <span
                                            key={code}
                                            className="rounded border bg-background px-2.5 py-1 text-center"
                                        >
                                            {code}
                                        </span>
                                    ))}
                                </div>
                            </div>
                        )}

                        {twoFactorEnabled && (
                            <div className="flex flex-col gap-6 border-t pt-4">
                                <Form
                                    action="/account/two-factor/recovery-codes"
                                    method="post"
                                    className="flex flex-col gap-3"
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <div className="flex flex-col gap-1.5">
                                                <Label htmlFor="regen-password">
                                                    Confirm password to regenerate recovery codes
                                                </Label>
                                                <Input
                                                    id="regen-password"
                                                    name="password"
                                                    type="password"
                                                    required
                                                    autoComplete="current-password"
                                                />
                                                {errors.password && (
                                                    <p className="text-sm text-destructive-foreground">
                                                        {errors.password}
                                                    </p>
                                                )}
                                            </div>
                                            <div className="flex justify-end">
                                                <Button type="submit" variant="outline" loading={processing}>
                                                    Regenerate recovery codes
                                                </Button>
                                            </div>
                                        </>
                                    )}
                                </Form>

                                <Form action="/account/two-factor" method="delete" className="flex flex-col gap-3">
                                    {({ errors, processing }) => (
                                        <>
                                            <div className="flex flex-col gap-1.5">
                                                <Label htmlFor="disable-password">
                                                    Confirm password to disable two-factor
                                                </Label>
                                                <Input
                                                    id="disable-password"
                                                    name="password"
                                                    type="password"
                                                    required
                                                    autoComplete="current-password"
                                                />
                                                {errors.password && (
                                                    <p className="text-sm text-destructive-foreground">
                                                        {errors.password}
                                                    </p>
                                                )}
                                            </div>
                                            <div className="flex justify-end">
                                                <Button type="submit" variant="destructive" loading={processing}>
                                                    Disable two-factor
                                                </Button>
                                            </div>
                                        </>
                                    )}
                                </Form>
                            </div>
                        )}
                    </CardContent>
                </Card>
                <SignInSessionsCard sessions={sessions} />
                <TrustedDevicesCard devices={trustedDevices} />
            </div>
        </Shell>
    );
}
