import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function VerifyEmail({ email }: { email: string }) {
    const status = usePage().flash.verificationStatus;
    return (
        <main className="flex min-h-screen items-center justify-center p-6">
            <Head title="Verify your email" />
            <Card className="w-full max-w-md">
                <CardHeader>
                    <CardTitle>Verify your email</CardTitle>
                    <CardDescription>
                        Open the link we sent to {email} to continue setting up your property.
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    {typeof status === 'string' && (
                        <p role="status" className="text-sm">
                            {status}
                        </p>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <Form action="/email/verification-notification" method="post">
                            {({ processing }) => (
                                <Button type="submit" loading={processing}>
                                    Send a new link
                                </Button>
                            )}
                        </Form>
                        <Form action="/logout" method="post">
                            <Button type="submit" variant="outline">
                                Sign out
                            </Button>
                        </Form>
                    </div>
                </CardContent>
            </Card>
        </main>
    );
}
