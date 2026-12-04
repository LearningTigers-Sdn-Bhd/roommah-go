import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function TwoFactorChallenge() {
    const [useRecovery, setUseRecovery] = useState(false);

    return (
        <>
            <Head title="Two-factor authentication" />
            <main className="flex min-h-screen items-center justify-center p-6">
                <Card className="w-full max-w-sm">
                    <CardHeader>
                        <CardTitle>{useRecovery ? 'Recovery code' : 'Two-factor authentication'}</CardTitle>
                        <CardDescription>
                            {useRecovery
                                ? 'Enter one of your saved one-time recovery codes to sign in.'
                                : 'Enter the 6-digit code from your authenticator app.'}
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <Form action="/two-factor-challenge" method="post" className="flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    {useRecovery ? (
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="recovery_code">Recovery code</Label>
                                            <Input
                                                id="recovery_code"
                                                name="recovery_code"
                                                type="text"
                                                autoComplete="one-time-code"
                                                required
                                                placeholder="XXXXX-XXXXX"
                                                className="font-mono tracking-wider uppercase"
                                            />
                                            {errors.recovery_code && (
                                                <p className="text-sm text-destructive-foreground">
                                                    {errors.recovery_code}
                                                </p>
                                            )}
                                        </div>
                                    ) : (
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="code">Authentication code</Label>
                                            <Input
                                                id="code"
                                                name="code"
                                                type="text"
                                                inputMode="numeric"
                                                autoComplete="one-time-code"
                                                maxLength={6}
                                                required
                                                placeholder="123456"
                                                className="font-mono tabular-nums tracking-widest"
                                            />
                                            {errors.code && (
                                                <p className="text-sm text-destructive-foreground">{errors.code}</p>
                                            )}
                                        </div>
                                    )}
                                    <Button type="submit" loading={processing} className="w-full">
                                        Verify and sign in
                                    </Button>
                                </>
                            )}
                        </Form>
                        <div className="flex flex-col gap-1">
                            <Button type="button" variant="ghost" size="sm" onClick={() => setUseRecovery((v) => !v)}>
                                {useRecovery ? 'Use an authenticator code instead' : 'Use a recovery code'}
                            </Button>
                            <Link href="/login" className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
                                Back to sign in
                            </Link>
                        </div>
                    </CardContent>
                </Card>
            </main>
        </>
    );
}
