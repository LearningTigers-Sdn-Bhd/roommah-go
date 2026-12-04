import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type Props = {
    valid: boolean;
    token: string;
    email: string;
};

export default function ResetPassword({ valid, token, email }: Props) {
    return (
        <>
            <Head title="Set new password" />
            <main className="flex min-h-screen items-center justify-center p-6">
                <Card className="w-full max-w-sm">
                    <CardHeader>
                        <CardTitle>{valid ? 'Set a new password' : 'Reset link expired'}</CardTitle>
                        <CardDescription>
                            {valid
                                ? 'Choose a new password with at least 8 characters.'
                                : 'This password reset link is invalid or has expired.'}
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {valid ? (
                            <Form action="/reset-password" method="post" className="flex flex-col gap-4">
                                {({ errors, processing }) => (
                                    <>
                                        <input type="hidden" name="token" value={token} />
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="email">Email</Label>
                                            <Input
                                                id="email"
                                                name="email"
                                                type="email"
                                                value={email}
                                                readOnly
                                                autoComplete="username"
                                            />
                                            {errors.email && (
                                                <p className="text-sm text-destructive-foreground">{errors.email}</p>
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
                                            <Label htmlFor="password_confirmation">Confirm password</Label>
                                            <Input
                                                id="password_confirmation"
                                                name="password_confirmation"
                                                type="password"
                                                minLength={8}
                                                required
                                                autoComplete="new-password"
                                            />
                                        </div>
                                        <Button type="submit" loading={processing} className="w-full">
                                            Reset password
                                        </Button>
                                    </>
                                )}
                            </Form>
                        ) : (
                            <Link href="/forgot-password" className={buttonVariants({ variant: 'outline' })}>
                                Request a new link
                            </Link>
                        )}
                    </CardContent>
                </Card>
            </main>
        </>
    );
}
