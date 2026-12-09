import { MessagesSquare } from 'lucide-react';
import { useId, useRef, useState, type FormEvent } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { jsonRequest } from '@/lib/json-request';

type Message = { role: 'user' | 'assistant'; content: string };
type QuoteCard = {
    url?: string;
    current_choice?: boolean;
    offer: { unit_type: string; rate_plan: string; currency: string; total: string };
};
type Reply = {
    thread: string;
    text: string;
    cards: QuoteCard[] | null;
    draft?: { type: string; details: string };
    confirmation?: string;
    request_sent?: boolean;
};

export function AssistantChat({
    url,
    label = 'Ask us',
    contact,
    identity = '',
    persist = false,
    requestHref,
}: {
    url: string;
    label?: string;
    contact?: string;
    identity?: string;
    persist?: boolean;
    requestHref?: string;
}) {
    const field = useId();
    const bottom = useRef<HTMLDivElement>(null);
    const [open, setOpen] = useState(false);
    const [messages, setMessages] = useState<Message[]>([]);
    const [thread, setThread] = useState('');
    const [text, setText] = useState('');
    const [reply, setReply] = useState<Reply>();
    const [cards, setCards] = useState<QuoteCard[]>([]);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const storageKey = 'roommah:chat:' + url.split('?')[0] + ':' + identity;

    function forget() {
        (persist ? localStorage : sessionStorage).removeItem(storageKey);
        setMessages([]);
        setThread('');
        setReply(undefined);
        setCards([]);
        setError('');
    }

    async function changeOpen(next: boolean) {
        setOpen(next);
        if (!next || thread || busy) return;
        const saved = (persist ? localStorage : sessionStorage).getItem(storageKey);
        if (!saved) return;
        setBusy(true);
        try {
            const response = await fetch(url, {
                headers: { Accept: 'application/json', 'X-Chat-Thread': saved },
                cache: 'no-store',
            });
            if (response.status === 404 || response.status === 409) {
                forget();
                return;
            }
            if (!response.ok) throw new Error('This chat could not be opened. Check your link and try again.');
            const history = (await response.json()) as {
                thread: string;
                messages: Message[] | null;
                cards: QuoteCard[] | null;
            };
            setMessages(history.messages ?? []);
            setCards(history.cards ?? []);
            setThread(history.thread);
        } catch (problem) {
            setError(problem instanceof Error ? problem.message : 'This chat could not be opened.');
        } finally {
            setBusy(false);
        }
    }

    async function send(message: string, confirmation?: string) {
        if (!message.trim() || busy) return;
        const old = messages;
        setBusy(true);
        setError('');
        setMessages([...old, { role: 'user', content: message }]);
        try {
            const result = await jsonRequest<Reply>(url, 'POST', {
                thread,
                text: message,
                language: navigator.language,
                confirmation,
            });
            (persist ? localStorage : sessionStorage).setItem(storageKey, result.thread);
            setThread(result.thread);
            setMessages((current) => [...current, { role: 'assistant', content: result.text }]);
            setText('');
            setReply(result);
            if (result.cards) setCards(result.cards);
            requestAnimationFrame(() => bottom.current?.scrollIntoView({ block: 'end' }));
        } catch (problem) {
            setMessages(old);
            setError(problem instanceof Error ? problem.message : 'The message could not be sent. Try again.');
        } finally {
            setBusy(false);
        }
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        void send(text);
    }

    return (
        <Dialog open={open} onOpenChange={(next) => void changeOpen(next)}>
            <DialogTrigger render={<Button size="sm" variant="outline" />}>
                <MessagesSquare aria-hidden="true" />
                {label}
            </DialogTrigger>
            <DialogPopup className="min-h-96 sm:fixed sm:inset-y-4 sm:end-4 sm:w-lg" bottomStickOnMobile>
                <DialogHeader>
                    <DialogTitle>{label}</DialogTitle>
                    <DialogDescription>
                        You are chatting with an AI assistant.
                        {contact && (
                            <a href={contact} className="ms-1 underline">
                                Contact the property
                            </a>
                        )}
                    </DialogDescription>
                </DialogHeader>
                <DialogPanel className="flex flex-1 flex-col gap-3" aria-busy={busy}>
                    <ol className="grid gap-2" aria-live="polite" aria-label="Conversation">
                        {messages.map((message, index) => (
                            <li key={index} className="grid gap-1 rounded-lg border p-3 text-sm">
                                <span className="font-medium text-muted-foreground">
                                    {message.role === 'user' ? 'You' : 'Assistant'}
                                </span>
                                <span className="wrap-anywhere whitespace-pre-wrap">{message.content}</span>
                            </li>
                        ))}
                    </ol>
                    {cards.map(({ offer, url: link, current_choice }, index) => (
                        <div key={index} className="grid gap-2 rounded-lg border p-3 text-sm">
                            <span>
                                {offer.unit_type} · {offer.rate_plan}
                                {current_choice && ' · Your choice'}
                            </span>
                            <span className="font-medium tabular-nums">
                                {offer.currency} {offer.total}
                            </span>
                            {link && (
                                <a className={buttonVariants({ size: 'sm' })} href={link}>
                                    Review quote
                                </a>
                            )}
                        </div>
                    ))}
                    {reply?.draft && reply.confirmation && (
                        <div className="grid gap-2 rounded-lg border p-3 text-sm">
                            <span>{reply.draft.details}</span>
                            <Button
                                size="sm"
                                disabled={busy}
                                onClick={() => void send('Yes, send this request.', reply.confirmation)}
                            >
                                Confirm guest request
                            </Button>
                        </div>
                    )}
                    {reply?.request_sent && (
                        <p className="text-sm" role="status">
                            Request sent to the property team.
                            {requestHref && (
                                <a href={requestHref} className="ms-1 underline" onClick={() => setOpen(false)}>
                                    View guest requests
                                </a>
                            )}
                        </p>
                    )}
                    {error && (
                        <p className="text-sm text-destructive-foreground" role="alert">
                            {error}
                        </p>
                    )}
                    <div ref={bottom} />
                </DialogPanel>
                <DialogFooter className="flex-col items-stretch">
                    <form className="flex items-end gap-2" onSubmit={submit}>
                        <div className="grid flex-1 gap-1">
                            <Label htmlFor={field}>Message</Label>
                            <Input
                                id={field}
                                value={text}
                                onChange={(event) => setText(event.target.value)}
                                maxLength={4000}
                                disabled={busy}
                                required
                            />
                        </div>
                        <Button type="submit" loading={busy}>
                            Send
                        </Button>
                    </form>
                    {thread && (
                        <Button className="self-start" size="sm" variant="ghost" onClick={forget} disabled={busy}>
                            Start a new chat
                        </Button>
                    )}
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
