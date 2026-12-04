import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface VerifyDeviceProps {
    email: string;
    resendInSeconds: number;
}

export default function VerifyDevice({ email, resendInSeconds }: VerifyDeviceProps) {
    return (
        <>
            <Head title="Verify this browser" />
            <main className="flex min-h-screen items-center justify-center p-6">
                <Card className="w-full max-w-sm">
                    <CardHeader>
                        <CardTitle>Check your email</CardTitle>
                        <CardDescription>
                            We sent a 6-digit sign-in code to{' '}
                            <span className="font-medium text-foreground">{email}</span>. It expires in 15 minutes.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <Form action="/login/verify-device" method="post" className="flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="code">Sign-in code</Label>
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
                                    <Button type="submit" loading={processing} className="w-full">
                                        Verify and continue
                                    </Button>
                                </>
                            )}
                        </Form>
                        <Form action="/login/verify-device/resend" method="post">
                            {({ processing }) => (
                                <Button
                                    type="submit"
                                    variant="outline"
                                    size="sm"
                                    loading={processing}
                                    className="w-full"
                                >
                                    {resendInSeconds > 0 ? `Resend code (${resendInSeconds}s)` : 'Send a new code'}
                                </Button>
                            )}
                        </Form>
                        <Link href="/login" className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
                            Back to sign in
                        </Link>
                    </CardContent>
                </Card>
            </main>
        </>
    );
}
