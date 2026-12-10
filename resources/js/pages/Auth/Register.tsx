import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AuthShell } from '@/layouts/auth-shell';
import { cn } from '@/lib/utils';

const fields = [
    { name: 'name', label: 'Your name', type: 'text', autoComplete: 'name' },
    { name: 'property_name', label: 'Property name', type: 'text', autoComplete: 'organization' },
    { name: 'email', label: 'Email address', type: 'email', autoComplete: 'email' },
    { name: 'password', label: 'Password', type: 'password', autoComplete: 'new-password' },
    { name: 'password_confirmation', label: 'Confirm password', type: 'password', autoComplete: 'new-password' },
];

export default function Register({ partnerName }: { partnerName?: string }) {
    const description = partnerName
        ? `You’re joining through ${partnerName}.`
        : 'Use an email you can verify. You’ll finish setting up your property after signing in.';

    return (
        <>
            <Head title="Create your Roommah account" />
            <AuthShell title="Create account." description={description}>
                <Form action="/register" method="post" resetOnSuccess className="grid gap-5 sm:grid-cols-2">
                    {({ errors, processing }) => (
                        <>
                            {fields.map(({ name, label, type, autoComplete }) => {
                                const errorId = errors[name] ? name + '-error' : undefined;
                                const hintId = name === 'password' ? 'password-hint' : undefined;
                                const description = [hintId, errorId].filter(Boolean).join(' ') || undefined;

                                return (
                                    <div
                                        key={name}
                                        className={cn(
                                            'grid min-w-0 gap-2',
                                            name !== 'name' && name !== 'property_name' && 'sm:col-span-2',
                                        )}
                                    >
                                        <Label htmlFor={name}>{label}</Label>
                                        <Input
                                            id={name}
                                            name={name}
                                            type={type}
                                            autoComplete={autoComplete}
                                            aria-invalid={Boolean(errorId)}
                                            aria-describedby={description}
                                            required
                                            className="[&_input]:h-11"
                                        />
                                        {hintId && (
                                            <p id={hintId} className="text-sm text-muted-foreground">
                                                Use at least 8 characters.
                                            </p>
                                        )}
                                        {errorId && (
                                            <p
                                                id={errorId}
                                                role="alert"
                                                className="text-sm text-destructive-foreground"
                                            >
                                                {errors[name]}
                                            </p>
                                        )}
                                    </div>
                                );
                            })}
                            <Button type="submit" size="xl" loading={processing} className="w-full sm:col-span-2">
                                Create account
                            </Button>
                        </>
                    )}
                </Form>
                <Link href="/login" className={buttonVariants({ variant: 'outline', size: 'xl', className: 'w-full' })}>
                    Back to sign in
                </Link>
            </AuthShell>
        </>
    );
}
