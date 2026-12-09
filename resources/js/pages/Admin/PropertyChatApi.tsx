import { Form, Head, Link, usePage } from '@inertiajs/react';
import { Copy } from 'lucide-react';
import { useState } from 'react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type ConnectionRow = {
    id: number;
    name: string;
    status: BadgeData;
    revokedAt: string | null;
    revokeUrl: string;
};

type Props = {
    name: string;
    keyStatus: BadgeData;
    connections: ConnectionRow[];
    storeUrl: string;
    featuresUrl: string;
    messageUrl: string;
};

export default function PropertyChatApi({ name, keyStatus, connections, storeUrl, featuresUrl, messageUrl }: Props) {
    const page = usePage();
    const tokenFlash = typeof page.flash?.aiConnectionToken === 'string' ? page.flash.aiConnectionToken : null;
    const [copied, setCopied] = useState(false);

    async function copyToken(token: string) {
        try {
            await navigator.clipboard.writeText(token);
            setCopied(true);
        } catch {
            setCopied(false);
        }
    }

    return (
        <AppLayout title={`${name} · Chat API`}>
            <Head title={`${name} · Chat API`} />
            <Link href={featuresUrl} className="self-start text-sm underline">
                Back to features
            </Link>

            <div className="flex flex-col gap-5">
                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">Send a message</CardTitle>
                        <CardDescription>
                            Send the same thread reference for each message in a conversation. Reuse the idempotency key
                            when retrying a message.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <pre className="overflow-x-auto rounded-md bg-muted p-3 text-xs">{`POST ${messageUrl}
Authorization: Bearer <connection token>
Content-Type: application/json
Idempotency-Key: <message ID>

{"channel":"whatsapp","thread":"60123456789@c.us","message":"When is check-in?","guest_name":"Aisha"}

200 {"thread_id":"…","reply":"…","escalated":false}`}</pre>
                    </CardContent>
                </Card>
                {tokenFlash && (
                    <Card className="border-primary/40">
                        <CardHeader>
                            <CardTitle className="text-base">Connection created</CardTitle>
                            <CardDescription>Copy this bearer token now. It will not be shown again.</CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-wrap items-center gap-3">
                            <code className="rounded-md bg-muted px-3 py-2 font-mono text-xs break-all">
                                {tokenFlash}
                            </code>
                            <Button type="button" size="sm" variant="outline" onClick={() => copyToken(tokenFlash)}>
                                <Copy className="size-3.5" aria-hidden="true" />
                                {copied ? 'Copied' : 'Copy token'}
                            </Button>
                        </CardContent>
                    </Card>
                )}

                <Card>
                    <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-col gap-1">
                            <CardTitle className="text-base">Property OpenAI key</CardTitle>
                        </div>
                        <StatusBadge badge={keyStatus} />
                    </CardHeader>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Connections</CardTitle>
                        <CardDescription>
                            Use a connection token to send messages from WhatsApp or another channel.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-5">
                        <Form action={storeUrl} method="post" className="flex flex-wrap items-end gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                                        <Label htmlFor="connection-name">Connection name</Label>
                                        <Input
                                            id="connection-name"
                                            name="name"
                                            maxLength={100}
                                            placeholder="n8n – WhatsApp"
                                            required
                                        />
                                        {errors.name && (
                                            <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                        )}
                                    </div>
                                    <Button type="submit" loading={processing}>
                                        Add connection
                                    </Button>
                                </>
                            )}
                        </Form>

                        <div className="overflow-x-auto rounded-lg border">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Name</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {connections.length === 0 ? (
                                        <TableRow>
                                            <TableCell colSpan={3} className="text-center text-muted-foreground">
                                                No connections yet.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        connections.map((conn) => (
                                            <TableRow key={conn.id}>
                                                <TableCell className="font-medium">{conn.name}</TableCell>
                                                <TableCell>
                                                    <StatusBadge badge={conn.status} />
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {conn.revokedAt === null && <RevokeDialog url={conn.revokeUrl} />}
                                                </TableCell>
                                            </TableRow>
                                        ))
                                    )}
                                </TableBody>
                            </Table>
                        </div>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}

function RevokeDialog({ url }: { url: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" size="sm" />}>Revoke</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Revoke this connection?</DialogTitle>
                    <DialogDescription>Revoking this connection invalidates its bearer token.</DialogDescription>
                </DialogHeader>
                <Form action={url} method="delete" onSuccess={() => setOpen(false)}>
                    {({ processing }) => (
                        <DialogFooter>
                            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
                            <Button type="submit" variant="destructive" loading={processing}>
                                Revoke
                            </Button>
                        </DialogFooter>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
