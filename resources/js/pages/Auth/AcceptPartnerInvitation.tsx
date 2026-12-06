import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function AcceptPartnerInvitation({ email }: { email: string }) {
    const { url } = usePage();
    return (
        <main className="flex min-h-screen items-center justify-center p-6">
            <Head title="Accept partner invitation" />
            <Card className="w-full max-w-md">
                <CardHeader>
                    <CardTitle>Set up your partner account</CardTitle>
                    <CardDescription>{email}</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={url} method="post" className="flex flex-col gap-3">
                        {({ errors, processing }) => (
                            <>
                                <Label htmlFor="partner-accept-name">Your name</Label>
                                <Input id="partner-accept-name" name="name" autoComplete="name" required />
                                {errors.name && <p role="alert">{errors.name}</p>}
                                <Label htmlFor="partner-password">Password</Label>
                                <Input
                                    id="partner-password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    minLength={8}
                                    required
                                />
                                {errors.password && <p role="alert">{errors.password}</p>}
                                <Label htmlFor="partner-confirm">Confirm password</Label>
                                <Input
                                    id="partner-confirm"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    minLength={8}
                                    required
                                />
                                <Button type="submit" loading={processing}>
                                    Accept invitation
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </main>
    );
}
