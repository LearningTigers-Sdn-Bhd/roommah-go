import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

import type { WebhookEndpoint, WebhookEvent } from './types';

export function WebhookSecret() {
    const secret = usePage().flash.webhookSecret;
    const [closed, setClosed] = useState<string | null>(null);
    const [copied, setCopied] = useState<string | null>(null);
    if (typeof secret !== 'string' || secret === closed) return null;

    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) setClosed(secret);
            }}
        >
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Signing secret</DialogTitle>
                    <DialogDescription>Copy this secret to your receiver. It is shown once.</DialogDescription>
                </DialogHeader>
                <DialogPanel>
                    <code className="block rounded-md border p-3 font-mono text-sm break-all">{secret}</code>
                </DialogPanel>
                <DialogFooter>
                    <Button
                        onClick={async () => {
                            await navigator.clipboard.writeText(secret);
                            setCopied(secret);
                        }}
                    >
                        {copied === secret ? 'Copied' : 'Copy secret'}
                    </Button>
                    <DialogClose render={<Button variant="outline" />}>Done</DialogClose>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}

export function WebhookTest({
    path,
    endpoint,
    events,
}: {
    path: string;
    endpoint: WebhookEndpoint;
    events: WebhookEvent[];
}) {
    const items = events.filter(({ value }) => endpoint.events?.some(({ event }) => event === value));
    return (
        <Dialog>
            <DialogTrigger render={<Button variant="outline" size="sm" />}>Send test</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Send test event</DialogTitle>
                    <DialogDescription>Send sample data to {endpoint.name}.</DialogDescription>
                </DialogHeader>
                <Form action={`${path}/tests`} method="post">
                    {({ processing, errors }) => (
                        <>
                            <DialogPanel className="grid gap-2">
                                <Label id={`test-event-${endpoint.id}`}>Event</Label>
                                <Select items={items} name="event" defaultValue={items[0]?.value}>
                                    <SelectTrigger aria-labelledby={`test-event-${endpoint.id}`}>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {items.map(({ value, label }) => (
                                            <SelectItem key={value} value={value}>
                                                {label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                                {errors.event && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.event}
                                    </p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="submit" loading={processing}>
                                    Send test
                                </Button>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}

export function RotateWebhookSecret({ path }: { path: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="ghost" size="sm" />}>Rotate secret</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Rotate signing secret?</DialogTitle>
                    <DialogDescription>
                        Replace the secret in your receiver to verify future requests.
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <Form action={`${path}/secret`} method="post" onSuccess={() => setOpen(false)}>
                        {({ processing }) => (
                            <Button type="submit" loading={processing}>
                                Rotate secret
                            </Button>
                        )}
                    </Form>
                    <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
