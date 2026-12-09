import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

export type Contact = {
    id: number;
    name: string | null;
    phone: string;
    channel: string;
    guestId: number | null;
    archived: boolean;
    firstSeenAt: string;
    lastSeenAt: string;
    threads: number;
    handovers: number;
};

const channels = [
    { value: '', label: 'All channels' },
    { value: 'whatsapp', label: 'WhatsApp' },
    { value: 'instagram', label: 'Instagram' },
    { value: 'messenger', label: 'Messenger' },
    { value: 'telegram', label: 'Telegram' },
    { value: 'other', label: 'Other' },
];

export function channelLabel(channel: string) {
    return channels.find(({ value }) => value === channel)?.label ?? channel;
}

type Query = { channel: string; q: string; from: string; to: string; page: number };

export default function AiContacts({
    base,
    query,
    rows,
    more,
}: {
    base: string;
    query: Query;
    rows: Contact[];
    more: boolean;
}) {
    const inbox = base.slice(0, -'/contacts'.length);
    const format = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

    function pageLink(page: number) {
        return base + '?' + new URLSearchParams({ ...query, page: String(page) });
    }

    return (
        <AppLayout title="Chat contacts">
            <Head title="Chat contacts" />
            <nav aria-label="Chat inbox tabs" className="flex flex-wrap gap-2">
                <Link href={inbox} className={buttonVariants({ variant: 'ghost' })}>
                    Handed over
                </Link>
                <Link href={inbox + '?tab=all'} className={buttonVariants({ variant: 'ghost' })}>
                    All
                </Link>
                <Link href={base} aria-current="page" className={buttonVariants({ variant: 'secondary' })}>
                    Contacts
                </Link>
            </nav>
            <Form method="get" action={base} className="flex flex-wrap items-end gap-3">
                <div className="grid gap-1">
                    <Label htmlFor="contact-search">Name or phone</Label>
                    <Input id="contact-search" name="q" defaultValue={query.q} />
                </div>
                <div className="grid gap-1">
                    <Label id="contact-channel">Channel</Label>
                    <Select name="channel" defaultValue={query.channel} items={channels}>
                        <SelectTrigger aria-labelledby="contact-channel">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {channels.map(({ value, label }) => (
                                <SelectItem key={value} value={value}>
                                    {label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
                <div className="grid gap-1">
                    <Label htmlFor="contact-from">Last message from</Label>
                    <Input id="contact-from" type="date" name="from" defaultValue={query.from} />
                </div>
                <div className="grid gap-1">
                    <Label htmlFor="contact-to">Last message through</Label>
                    <Input id="contact-to" type="date" name="to" defaultValue={query.to} />
                </div>
                <Button type="submit" variant="outline">
                    Apply filters
                </Button>
            </Form>
            <Card>
                {rows.length ? (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                {['Name', 'Phone', 'Channel', 'Threads', 'Handovers', 'Last message'].map((label) => (
                                    <TableHead key={label}>{label}</TableHead>
                                ))}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {rows.map((row) => (
                                <TableRow key={row.id}>
                                    <TableCell>
                                        <Link href={`${base}/${row.id}`} className="font-medium underline">
                                            {row.name || 'Guest'}
                                        </Link>
                                        {row.guestId && (
                                            <span className="ms-2 text-muted-foreground">
                                                {row.archived ? 'Archived' : 'Linked'}
                                            </span>
                                        )}
                                    </TableCell>
                                    <TableCell className="tabular-nums">{row.phone || '—'}</TableCell>
                                    <TableCell>{channelLabel(row.channel)}</TableCell>
                                    <TableCell className="tabular-nums">{row.threads}</TableCell>
                                    <TableCell className="tabular-nums">{row.handovers}</TableCell>
                                    <TableCell className="tabular-nums">
                                        {format.format(new Date(row.lastSeenAt))}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                ) : (
                    <p className="p-6 text-sm text-muted-foreground">No contacts match these filters.</p>
                )}
            </Card>
            {(query.page > 1 || more) && (
                <nav className="flex justify-end gap-2" aria-label="Contact pages">
                    {query.page > 1 && (
                        <Link href={pageLink(query.page - 1)} className={buttonVariants({ variant: 'outline' })}>
                            Previous
                        </Link>
                    )}
                    {more && (
                        <Link href={pageLink(query.page + 1)} className={buttonVariants({ variant: 'outline' })}>
                            Next
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
