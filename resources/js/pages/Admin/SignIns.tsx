import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Event = {
    id: number;
    occurred_at: string;
    user_id: number | null;
    name: string | null;
    email: string | null;
    result: string;
    ip: string;
    browser: string;
    os: string;
};

type Props = {
    events: Event[];
    user: number;
    result: string;
    page: number;
    more: boolean;
};

const path = '/admin/sign-in-log';

export default function SignIns({ events, user, result, page, more }: Props) {
    const pageUrl = (next: number) =>
        `${path}?${new URLSearchParams({ user: String(user), result, page: String(next) })}`;
    return (
        <AppLayout title="Sign-in log">
            <Head title="Sign-in log" />
            <Form action={path} method="get" className="flex flex-wrap items-end gap-3">
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="sign-in-user">User ID</Label>
                    <Input id="sign-in-user" name="user" type="number" min={1} defaultValue={user || ''} />
                </div>
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="sign-in-result">Result</Label>
                    <select
                        id="sign-in-result"
                        name="result"
                        className="h-8 rounded-md border bg-background px-2 text-sm"
                        defaultValue={result}
                    >
                        <option value="">All results</option>
                        <option value="succeeded">Signed in</option>
                        <option value="failed">Failed</option>
                        <option value="two_factor_failed">Verification failed</option>
                        <option value="locked_out">Locked out</option>
                    </select>
                </div>
                <Button type="submit" variant="outline">
                    Filter
                </Button>
            </Form>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Time (MYT)</TableHead>
                        <TableHead>Account</TableHead>
                        <TableHead>Result</TableHead>
                        <TableHead>IP address</TableHead>
                        <TableHead>Device</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {events.map((event) => (
                        <TableRow key={event.id}>
                            <TableCell className="tabular-nums">
                                {new Intl.DateTimeFormat('en-MY', {
                                    timeZone: 'Asia/Kuala_Lumpur',
                                    dateStyle: 'medium',
                                    timeStyle: 'short',
                                }).format(new Date(event.occurred_at))}
                            </TableCell>
                            <TableCell>
                                {event.user_id ? (
                                    <Link href={`${path}?user=${event.user_id}`} className="underline">
                                        {event.name} · {event.email}
                                    </Link>
                                ) : (
                                    'Unknown account'
                                )}
                            </TableCell>
                            <TableCell>{event.result.replaceAll('_', ' ')}</TableCell>
                            <TableCell className="font-mono">{event.ip || '—'}</TableCell>
                            <TableCell>
                                {event.browser} · {event.os}
                            </TableCell>
                        </TableRow>
                    ))}
                    {events.length === 0 && (
                        <TableRow>
                            <TableCell colSpan={5}>No sign-in events match these filters.</TableCell>
                        </TableRow>
                    )}
                </TableBody>
            </Table>
            <div className="flex gap-2">
                {page > 1 && (
                    <Link href={pageUrl(page - 1)} className={buttonVariants({ variant: 'outline' })}>
                        Previous
                    </Link>
                )}
                {more && (
                    <Link href={pageUrl(page + 1)} className={buttonVariants({ variant: 'outline' })}>
                        Next
                    </Link>
                )}
            </div>
        </AppLayout>
    );
}
