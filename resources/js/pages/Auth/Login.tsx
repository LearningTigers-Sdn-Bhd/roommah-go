import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function Login() {
    const registrationStatus = usePage().flash.registrationStatus;
    return (
        <>
            <Head title="Sign in" />
            <main className="grid min-h-screen lg:grid-cols-2">
                <div
                    className="hidden flex-col justify-between p-10 text-white lg:flex"
                    style={{ background: 'var(--gradient)' }}
                >
                    <span className="text-lg font-semibold tracking-tight">Roommah</span>
                    <div className="flex flex-col gap-2">
                        <h1 className="text-3xl font-semibold tracking-tight">
                            Short-term rental operations, kept clear.
                        </h1>
                        <p className="max-w-md text-sm opacity-90">
                            Units, stays, nightly postings, and an immutable ledger in one place.
                        </p>
                    </div>
                </div>
                <div className="flex items-center justify-center p-6">
                    <Card className="w-full max-w-sm">
                        <CardHeader>
                            <CardTitle>Sign in to Roommah</CardTitle>
                            <CardDescription>
                                Enter your staff email and password to manage your property.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-4">
                            {typeof registrationStatus === 'string' && (
                                <p role="status" className="text-sm">
                                    {registrationStatus}
                                </p>
                            )}
                            <Form action="/login" method="post" className="flex flex-col gap-4">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="email">Email</Label>
                                            <Input
                                                id="email"
                                                name="email"
                                                type="email"
                                                autoComplete="email"
                                                required
                                                placeholder="host@roommah.test"
                                            />
                                            {errors.email && (
                                                <p className="text-sm text-destructive-foreground">{errors.email}</p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="password">Password</Label>
                                            <Input
                                                id="password"
                                                name="password"
                                                type="password"
                                                autoComplete="current-password"
                                                required
                                            />
                                            {errors.password && (
                                                <p className="text-sm text-destructive-foreground">{errors.password}</p>
                                            )}
                                        </div>
                                        <Button type="submit" loading={processing} className="w-full">
                                            Sign in
                                        </Button>
                                        <Link
                                            href="/forgot-password"
                                            className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                        >
                                            Forgot password?
                                        </Link>
                                    </>
                                )}
                            </Form>
                            <Link href="/register" className={buttonVariants({ variant: 'outline' })}>
                                Create an owner account
                            </Link>
                        </CardContent>
                    </Card>
                </div>
            </main>
        </>
    );
}
