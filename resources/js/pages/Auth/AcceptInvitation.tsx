import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type Props = {
    valid: boolean;
    email?: string;
    name?: string | null;
    acceptUrl?: string;
};

export default function AcceptInvitation({ valid, email, name, acceptUrl }: Props) {
    return (
        <>
            <Head title="Accept invitation" />
            <main className="flex min-h-screen items-center justify-center p-6">
                <Card className="w-full max-w-sm">
                    <CardHeader>
                        <CardTitle>{valid ? 'Join Roommah' : 'Invitation unavailable'}</CardTitle>
                        <CardDescription>
                            {valid
                                ? `Set your name and password for ${email}.`
                                : 'This invitation link is invalid, revoked, or has expired.'}
                        </CardDescription>
                    </CardHeader>
                    {valid && acceptUrl && (
                        <CardContent>
                            <Form action={acceptUrl} method="post" className="flex flex-col gap-4">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="name">Full name</Label>
                                            <Input id="name" name="name" defaultValue={name ?? ''} required />
                                            {errors.name && (
                                                <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="password">Password</Label>
                                            <Input
                                                id="password"
                                                name="password"
                                                type="password"
                                                minLength={8}
                                                required
                                            />
                                            {errors.password && (
                                                <p className="text-sm text-destructive-foreground">{errors.password}</p>
                                            )}
                                        </div>
                                        <Button type="submit" loading={processing} className="w-full">
                                            Accept invitation
                                        </Button>
                                    </>
                                )}
                            </Form>
                        </CardContent>
                    )}
                </Card>
            </main>
        </>
    );
}
