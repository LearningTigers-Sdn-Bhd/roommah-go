import { Form, Head, Link, usePage } from '@inertiajs/react';
import { ArrowRight, Eye, EyeOff } from 'lucide-react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';

import { AuthShell } from '@/layouts/auth-shell';

export default function Login() {
    const registrationStatus = usePage().flash.registrationStatus;
    const [showPassword, setShowPassword] = useState(false);

    return (
        <>
            <Head title="Sign in" />
            <AuthShell title="Welcome back." description="Sign in to manage your properties in Roommah.">
                {typeof registrationStatus === 'string' && (
                    <p role="status" className="rounded-md border border-border bg-muted p-3 text-sm">
                        {registrationStatus}
                    </p>
                )}
                <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-5">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-2">
                                <Label htmlFor="email">Email address</Label>
                                <Input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="email"
                                    required
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                    className="[&_input]:h-11"
                                />
                                {errors.email && (
                                    <p id="email-error" role="alert" className="text-sm text-destructive-foreground">
                                        {errors.email}
                                    </p>
                                )}
                            </div>
                            <div className="grid gap-2">
                                <div className="flex items-baseline justify-between gap-x-2 gap-y-1">
                                    <Label htmlFor="password">Password</Label>
                                    <Link
                                        href="/forgot-password"
                                        className="text-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
                                    >
                                        Forgot password?
                                    </Link>
                                </div>
                                <div className="relative">
                                    <Input
                                        id="password"
                                        name="password"
                                        type={showPassword ? 'text' : 'password'}
                                        autoComplete="current-password"
                                        required
                                        aria-invalid={Boolean(errors.password)}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                        className="[&_input]:h-11 [&_input]:pr-12"
                                    />
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        className="absolute top-1/2 right-1 -translate-y-1/2"
                                        aria-label={showPassword ? 'Hide password' : 'Show password'}
                                        aria-controls="password"
                                        onClick={() => setShowPassword(!showPassword)}
                                    >
                                        {showPassword ? <EyeOff aria-hidden="true" /> : <Eye aria-hidden="true" />}
                                    </Button>
                                </div>
                                {errors.password && (
                                    <p id="password-error" role="alert" className="text-sm text-destructive-foreground">
                                        {errors.password}
                                    </p>
                                )}
                            </div>
                            <Button type="submit" size="xl" loading={processing} className="w-full">
                                Sign in <ArrowRight aria-hidden="true" />
                            </Button>
                        </>
                    )}
                </Form>
                <div className="grid gap-4">
                    <div className="flex items-center gap-3 text-sm text-muted-foreground">
                        <Separator aria-hidden="true" className="flex-1" />
                        <span>or</span>
                        <Separator aria-hidden="true" className="flex-1" />
                    </div>
                    <Link
                        href="/register"
                        className={buttonVariants({ variant: 'outline', size: 'xl', className: 'w-full' })}
                    >
                        Create an owner account
                    </Link>
                </div>
            </AuthShell>
        </>
    );
}
