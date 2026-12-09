import { Head, Link } from '@inertiajs/react';

import { ContactLink, type GuestChoice } from '@/components/pms/ai-assistant/contact-link';
import { ChatTranscript, type Conversation } from '@/components/pms/ai-assistant/chat-transcript';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

import { channelLabel, type Contact } from './AiContacts';

type ThreadRow = { id: string; status: BadgeData; lastMessageAt: string; summary: string | null; turns: number };
type Props = {
    base: string;
    href: string;
    contact: Contact;
    details: boolean;
    canManage: boolean;
    canClose: boolean;
    choices?: GuestChoice[];
    threads?: ThreadRow[];
    thread?: Conversation;
    query: { page: number; guest: string };
    more?: boolean;
};

export default function AiContact({
    base,
    href,
    contact,
    details,
    canManage,
    canClose,
    choices = [],
    threads = [],
    thread,
    query,
    more,
}: Props) {
    const name = contact.name || 'Guest';
    const inbox = base.slice(0, -'/contacts'.length);
    const property = inbox.slice(0, -'/ai-chats'.length);
    const format = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
    const pageHref = query.page > 1 ? `${href}?page=${query.page}` : href;
    const matches = choices.filter((choice) => choice.exactMatch);

    return (
        <AppLayout
            title={name}
            actions={
                <>
                    {contact.guestId && (
                        <Link
                            href={`${property}/guests/${contact.guestId}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            Open guest profile
                        </Link>
                    )}
                    {canManage && (
                        <ContactLink
                            href={href}
                            search={query.guest}
                            choices={choices}
                            linked={Boolean(contact.guestId)}
                        />
                    )}
                </>
            }
        >
            <Head title={name + ' · Chat contacts'} />
            <Link href={base} className="w-fit text-sm underline">
                Back to contacts
            </Link>
            <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                <Badge variant="secondary">
                    {contact.archived ? 'Archived guest' : contact.guestId ? 'Linked' : 'Unlinked'}
                </Badge>
                <span>{channelLabel(contact.channel)}</span>
                {contact.phone && <span className="tabular-nums">{contact.phone}</span>}
                <span>First chat {format.format(new Date(contact.firstSeenAt))}</span>
            </div>
            {matches.length > 0 && (
                <p className="text-sm">
                    Phone matches {matches.map((match) => match.name).join(', ')}. Review the matches before linking.
                </p>
            )}
            <nav className="flex gap-2" aria-label="Contact tabs">
                <Link
                    href={href}
                    aria-current={!details ? 'page' : undefined}
                    className={buttonVariants({ variant: details ? 'ghost' : 'secondary' })}
                >
                    Threads ({contact.threads})
                </Link>
                <Link
                    href={href + '/details'}
                    aria-current={details ? 'page' : undefined}
                    className={buttonVariants({ variant: details ? 'secondary' : 'ghost' })}
                >
                    Details
                </Link>
            </nav>
            <Card>
                {details ? (
                    <CardContent className="grid gap-3 p-6">
                        <p>Last message {format.format(new Date(contact.lastSeenAt))}</p>
                        <p>
                            {contact.threads} threads · {contact.handovers} handovers
                        </p>
                    </CardContent>
                ) : threads.length ? (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                {['Last message', 'Status', 'Summary', 'Turns'].map((label) => (
                                    <TableHead key={label}>{label}</TableHead>
                                ))}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {threads.map((row) => (
                                <TableRow key={row.id}>
                                    <TableCell>
                                        <Link
                                            href={`${pageHref}${query.page > 1 ? '&' : '?'}thread=${row.id}`}
                                            className="underline"
                                            preserveScroll
                                        >
                                            {format.format(new Date(row.lastMessageAt))}
                                        </Link>
                                    </TableCell>
                                    <TableCell>
                                        <StatusBadge badge={row.status} />
                                    </TableCell>
                                    <TableCell>{row.summary || '—'}</TableCell>
                                    <TableCell className="tabular-nums">{row.turns}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                ) : (
                    <p className="p-6 text-sm text-muted-foreground">No conversations yet.</p>
                )}
            </Card>
            {!details && (query.page > 1 || more) && (
                <nav className="flex justify-end gap-2" aria-label="Thread pages">
                    {query.page > 1 && (
                        <Link
                            href={`${href}?page=${query.page - 1}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            Previous
                        </Link>
                    )}
                    {more && (
                        <Link
                            href={`${href}?page=${query.page + 1}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            Next
                        </Link>
                    )}
                </nav>
            )}
            {thread && <ChatTranscript thread={thread} base={inbox} closeUrl={pageHref} canClose={canClose} />}
        </AppLayout>
    );
}
