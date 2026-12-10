import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

interface Props {
    propertyName: string;
    storeUrl: string;
}

export default function InviteOwner({ propertyName, storeUrl }: Props) {
    return (
        <AppLayout title="Invite first owner">
            <Head title="Invite first owner" />
            <Card className="max-w-xl">
                <CardHeader>
                    <CardTitle>{propertyName}</CardTitle>
                    <CardDescription>The recipient has seven days to accept and set a password.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={storeUrl} method="post" className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-2">
                                    <Label htmlFor="owner-name">Owner name (optional)</Label>
                                    <Input id="owner-name" name="name" maxLength={200} />
                                    {errors.name && (
                                        <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-2">
                                    <Label htmlFor="owner-email">Owner email</Label>
                                    <Input id="owner-email" name="email" type="email" required />
                                    {errors.email && (
                                        <p className="text-sm text-destructive-foreground">{errors.email}</p>
                                    )}
                                </div>
                                <div className="flex gap-2">
                                    <Button type="submit" loading={processing}>
                                        Send invitation
                                    </Button>
                                    <Link href="/admin/properties" className={buttonVariants({ variant: 'outline' })}>
                                        Cancel
                                    </Link>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
