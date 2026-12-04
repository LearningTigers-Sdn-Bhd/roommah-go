import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function ForgotPassword() {
    return (
        <>
            <Head title="Forgot password" />
            <main className="flex min-h-screen items-center justify-center p-6">
                <Card className="w-full max-w-sm">
                    <CardHeader>
                        <CardTitle>Reset your password</CardTitle>
                        <CardDescription>Enter your email address and we will send you a reset link.</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <Form action="/forgot-password" method="post" className="flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="email">Email</Label>
                                        <Input id="email" name="email" type="email" autoComplete="email" required />
                                        {errors.email && (
                                            <p className="text-sm text-destructive-foreground">{errors.email}</p>
                                        )}
                                    </div>
                                    <Button type="submit" loading={processing} className="w-full">
                                        Send reset link
                                    </Button>
                                </>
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
