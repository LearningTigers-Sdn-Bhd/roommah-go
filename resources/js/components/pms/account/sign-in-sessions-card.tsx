import { Form } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type SignInSession = {
    id: number;
    browser: string;
    os: string;
    occurredAt: string;
    lastActiveAt: string;
    current: boolean;
};

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

export function SignInSessionsCard({ sessions }: { sessions: SignInSession[] }) {
    const others = sessions.filter((s) => !s.current).length;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Where you're signed in</CardTitle>
                <CardDescription>Sign-ins active in the last 30 days.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <ul className="flex flex-col divide-y text-sm">
                    {sessions.map((s) => (
                        <li key={s.id} className="flex items-center justify-between gap-3 py-2">
                            <div className="flex flex-col">
                                <span className="font-medium">
                                    {s.browser} on {s.os}
                                </span>
                                <span className="text-muted-foreground">
                                    Signed in {when(s.occurredAt)} · last active {when(s.lastActiveAt)}
                                </span>
                            </div>
                            {s.current && <Badge variant="secondary">This device</Badge>}
                        </li>
                    ))}
                </ul>
                {others > 0 && (
                    <Form
                        action="/account/other-sessions"
                        method="delete"
                        className="flex flex-col gap-2"
                        resetOnSuccess
                    >
                        {({ processing, errors }) => (
                            <>
                                <Label htmlFor="other-sessions-password">Your password</Label>
                                <Input
                                    id="other-sessions-password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                />
                                {errors.password && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.password}
                                    </p>
                                )}
                                <Button type="submit" variant="outline" className="w-fit" loading={processing}>
                                    Sign out other devices
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
