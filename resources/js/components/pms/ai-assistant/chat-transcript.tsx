import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';
import type { BadgeData } from '@/types/pms';

export type Conversation = {
    id: string;
    status: BadgeData;
    place: string;
    stayId: number | null;
    summary: string | null;
    messages: { id: number; role: 'user' | 'assistant'; content: string; createdAt: string }[] | null;
};

export function ChatTranscript({
    thread,
    base,
    closeUrl,
    canClose,
}: {
    thread: Conversation;
    base: string;
    closeUrl: string;
    canClose: boolean;
}) {
    const [confirming, setConfirming] = useState(false);
    const action = `${base}/${thread.id}`;
    const closed = thread.status.value === 'closed';

    return (
        <Dialog open onOpenChange={(open) => !open && router.visit(closeUrl, { preserveScroll: true })}>
            <DialogPopup className="sm:max-w-2xl">
                <DialogHeader>
                    <DialogTitle>Conversation</DialogTitle>
                    <DialogDescription className="flex flex-wrap items-center gap-2">
                        {thread.place}
                        <StatusBadge badge={thread.status} />
                    </DialogDescription>
                </DialogHeader>
                <DialogPanel className="grid gap-4">
                    {thread.summary && <p className="whitespace-pre-wrap text-sm">{thread.summary}</p>}
                    {thread.stayId && (
                        <Link
                            className="w-fit text-sm font-medium underline"
                            href={`${base.slice(0, -'/ai-chats'.length)}/stays/${thread.stayId}`}
                        >
                            View reservation
                        </Link>
                    )}
                    {thread.messages?.length ? (
                        <ol className="grid gap-3">
                            {thread.messages.map((message) => (
                                <li key={message.id} className="grid gap-1 rounded-lg border p-3">
                                    <p className="text-xs font-medium text-muted-foreground">
                                        {message.role === 'user' ? 'Guest' : 'Assistant'}
                                    </p>
                                    <p className="text-sm wrap-anywhere whitespace-pre-wrap">{message.content}</p>
                                </li>
                            ))}
                        </ol>
                    ) : (
                        <p className="text-sm text-muted-foreground">Messages are kept for 90 days.</p>
                    )}
                </DialogPanel>
                {canClose && !closed && (
                    <DialogFooter>
                        {confirming ? (
                            <>
                                <p className="self-center text-sm">Close this chat? The guest can start a new one.</p>
                                <Button variant="outline" onClick={() => setConfirming(false)}>
                                    Keep open
                                </Button>
                                <Form method="delete" action={action} options={{ preserveScroll: true }}>
                                    {({ processing }) => (
                                        <Button type="submit" variant="destructive" loading={processing}>
                                            Close chat
                                        </Button>
                                    )}
                                </Form>
                            </>
                        ) : (
                            <>
                                <Button variant="outline" onClick={() => setConfirming(true)}>
                                    Close chat
                                </Button>
                                {thread.status.value === 'escalated' && (
                                    <Form method="patch" action={action} options={{ preserveScroll: true }}>
                                        {({ processing }) => (
                                            <Button type="submit" loading={processing}>
                                                Resolve handover
                                            </Button>
                                        )}
                                    </Form>
                                )}
                            </>
                        )}
                    </DialogFooter>
                )}
            </DialogPopup>
        </Dialog>
    );
}
