import { Head, Link } from '@inertiajs/react';

import { ChatInboxFilters } from '@/components/pms/ai-assistant/chat-inbox-filters';
import { ChatTranscript, type Conversation } from '@/components/pms/ai-assistant/chat-transcript';
import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Chat = {
    id: string;
    place: string;
    status: BadgeData;
    lastMessageAt: string;
    escalatedAt: string | null;
    guest: string | null;
    unit: string | null;
    summary: string | null;
};
type Query = { tab: string; place: string; from: string; to: string };
type Props = {
    base: string;
    rows: Chat[] | null;
    query: Query;
    places: { value: string; label: string }[];
    page: number;
    more: boolean;
    waiting: number;
    canClose: boolean;
    thread?: Conversation;
};

export default function AiChats({ base, rows, query, places, page, more, waiting, canClose, thread }: Props) {
    const tab = query.tab === 'all' ? 'all' : '';
    const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

    function href(nextTab: string, nextPage = 1, threadId = '') {
        const params = new URLSearchParams();
        if (nextTab) params.set('tab', nextTab);
        if (query.place) params.set('place', query.place);
        if (query.from) params.set('from', query.from);
        if (query.to) params.set('to', query.to);
        if (nextPage > 1) params.set('page', String(nextPage));
        if (threadId) params.set('thread', threadId);
        return params.size ? `${base}?${params}` : base;
    }

    return (
        <AppLayout title="Chat handovers">
            <Head title="Chat handovers" />
            <div className="grid gap-4">
                <nav aria-label="Chat status" className="flex flex-wrap gap-2">
                    <Link
                        href={href('')}
                        aria-current={!tab ? 'page' : undefined}
                        className={buttonVariants({ variant: tab ? 'ghost' : 'secondary' })}
                    >
                        Handed over ({waiting})
                    </Link>
                    <Link
                        href={href('all')}
                        aria-current={tab ? 'page' : undefined}
                        className={buttonVariants({ variant: tab ? 'secondary' : 'ghost' })}
                    >
                        All
                    </Link>
                    <Link href={base + '/contacts'} className={buttonVariants({ variant: 'ghost' })}>
                        Contacts
                    </Link>
                </nav>
                <ChatInboxFilters base={base} places={places} {...query} tab={tab} />
                <Card>
                    {rows?.length ? (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Last message</TableHead>
                                    <TableHead>Thread ID</TableHead>
                                    <TableHead>Guest</TableHead>
                                    <TableHead>Place</TableHead>
                                    <TableHead>Unit</TableHead>
                                    <TableHead>Summary</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>Handed over</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell className="tabular-nums">
                                            <Link
                                                href={href(tab, page, row.id)}
                                                preserveScroll
                                                className="font-medium underline"
                                                aria-label={`Read chat ${row.id.slice(0, 8)}`}
                                            >
                                                {dateFormat.format(new Date(row.lastMessageAt))}
                                            </Link>
                                        </TableCell>
                                        <TableCell className="font-mono text-xs" title={row.id}>
                                            {row.id.slice(0, 8)}
                                        </TableCell>
                                        <TableCell>{row.guest ?? 'Guest'}</TableCell>
                                        <TableCell>{row.place}</TableCell>
                                        <TableCell>{row.unit ?? '—'}</TableCell>
                                        <TableCell className="max-w-xs truncate" title={row.summary ?? undefined}>
                                            {row.summary ?? '—'}
                                        </TableCell>
                                        <TableCell>
                                            <StatusBadge badge={row.status} />
                                        </TableCell>
                                        <TableCell className="tabular-nums">
                                            {row.escalatedAt ? dateFormat.format(new Date(row.escalatedAt)) : '—'}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    ) : (
                        <p className="px-6 py-10 text-center text-sm text-muted-foreground">
                            {tab ? 'No conversations match these filters.' : 'No handovers waiting.'}
                        </p>
                    )}
                </Card>
                {(page > 1 || more) && (
                    <nav className="flex justify-end gap-2" aria-label="Chat inbox pages">
                        {page > 1 && (
                            <Link href={href(tab, page - 1)} className={buttonVariants({ variant: 'outline' })}>
                                Previous
                            </Link>
                        )}
                        {more && (
                            <Link href={href(tab, page + 1)} className={buttonVariants({ variant: 'outline' })}>
                                Next
                            </Link>
                        )}
                    </nav>
                )}
            </div>
            {thread && (
                <ChatTranscript
                    key={thread.id}
                    thread={thread}
                    base={base}
                    closeUrl={href(tab, page)}
                    canClose={canClose}
                />
            )}
        </AppLayout>
    );
}
