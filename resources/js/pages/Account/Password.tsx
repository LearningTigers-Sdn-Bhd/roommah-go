import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import { OwnerLayout } from '@/layouts/owner-layout';
import { PortalLayout } from '@/layouts/portal-layout';
import type { AuthShared } from '@/types/pms';

export default function Password({ updateUrl }: { updateUrl: string }) {
    const page = usePage<{ auth?: AuthShared }>();
    const user = page.props.auth?.user;
    const Shell = user?.isCompanyUser ? PortalLayout : user?.isUnitOwner ? OwnerLayout : AppLayout;
    return (
        <Shell title="Account password">
            <Head title="Account password" />
            <Card className="max-w-lg">
                <CardHeader>
                    <CardTitle>Change password</CardTitle>
                    <CardDescription>Use at least 8 characters. Other sessions will be signed out.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={updateUrl} method="put" className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="current_password">Current password</Label>
                                    <Input
                                        id="current_password"
                                        name="current_password"
                                        type="password"
                                        required
                                        autoComplete="current-password"
                                    />
                                    {errors.current_password && (
                                        <p className="text-sm text-destructive-foreground">{errors.current_password}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="password">New password</Label>
                                    <Input
                                        id="password"
                                        name="password"
                                        type="password"
                                        minLength={8}
                                        required
                                        autoComplete="new-password"
                                    />
                                    {errors.password && (
                                        <p className="text-sm text-destructive-foreground">{errors.password}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="password_confirmation">Confirm new password</Label>
                                    <Input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        minLength={8}
                                        required
                                        autoComplete="new-password"
                                    />
                                </div>
                                <div className="flex justify-end">
                                    <Button type="submit" loading={processing}>
                                        Update password
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </Shell>
    );
}
