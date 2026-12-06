import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const fields = [
    { name: 'name', label: 'Your name', type: 'text', autoComplete: 'name' },
    { name: 'property_name', label: 'Property name', type: 'text', autoComplete: 'organization' },
    { name: 'email', label: 'Email', type: 'email', autoComplete: 'email' },
    { name: 'password', label: 'Password', type: 'password', autoComplete: 'new-password' },
    { name: 'password_confirmation', label: 'Confirm password', type: 'password', autoComplete: 'new-password' },
];

export default function Register({ partnerName }: { partnerName?: string }) {
    return (
        <main className="flex min-h-screen items-center justify-center p-6">
            <Head title="Create your Roommah account" />
            <Card className="w-full max-w-md">
                <CardHeader>
                    <CardTitle>Create your Roommah account</CardTitle>
                    <CardDescription>
                        {partnerName
                            ? `You’re joining through ${partnerName}.`
                            : 'Use an email you can verify. You’ll finish setting up your property after signing in.'}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action="/register" method="post" resetOnSuccess className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                {fields.map(({ name, label, type, autoComplete }) => (
                                    <div key={name} className="flex flex-col gap-1.5">
                                        <Label htmlFor={name}>{label}</Label>
                                        <Input id={name} name={name} type={type} autoComplete={autoComplete} required />
                                        {name === 'password' && (
                                            <p className="text-sm text-muted-foreground">Use at least 8 characters.</p>
                                        )}
                                        {errors[name] && (
                                            <p className="text-sm text-destructive-foreground">{errors[name]}</p>
                                        )}
                                    </div>
                                ))}
                                <Button type="submit" loading={processing}>
                                    Create account
                                </Button>
                                <Link href="/login" className={buttonVariants({ variant: 'ghost' })}>
                                    Sign in
                                </Link>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </main>
    );
}
