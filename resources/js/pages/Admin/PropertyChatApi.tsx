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
    lastUsedAt: string | null;
    revokedAt: string | null;
    createdAt: string;
    revokeUrl: string;
};

type TokenFlash = {
    name: string;
    token: string;
};

type Props = {
    code: string;
    name: string;
    hasKey: boolean;
    keyStatus: BadgeData;
    connections: ConnectionRow[];
    storeUrl: string;
    featuresUrl: string;
    apiUrl: string;
};

export default function PropertyChatApi({
    name,
    hasKey,
    keyStatus,
    connections,
    storeUrl,
    featuresUrl,
    apiUrl,
}: Props) {
    const page = usePage();
    const rawFlash = page.flash?.aiConnectionToken as TokenFlash | undefined;
    const tokenFlash = rawFlash && typeof rawFlash.token === 'string' ? rawFlash : null;
    const [copied, setCopied] = useState(false);

    const keyWarning = !hasKey || keyStatus.value === 'failing';

    function copyToken(token: string) {
        void navigator.clipboard?.writeText(token);
        setCopied(true);
    }

    return (
        <AppLayout title={`${name} · Chat API`}>
            <Head title={`${name} · Chat API`} />
            <Link href={featuresUrl} className="self-start text-sm underline">
                Back to features
            </Link>

            <div className="flex flex-col gap-5">
                {tokenFlash && (
                    <Card className="border-primary/40">
                        <CardHeader>
                            <CardTitle className="text-base">Connection created: {tokenFlash.name}</CardTitle>
                            <CardDescription>Copy this bearer token now. It will not be shown again.</CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-wrap items-center gap-3">
                            <code className="rounded-md bg-muted px-3 py-2 font-mono text-xs break-all">
                                {tokenFlash.token}
                            </code>
                            <Button
                                type="button"
                                size="sm"
                                variant="outline"
                                onClick={() => copyToken(tokenFlash.token)}
                            >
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
                            <CardDescription>
                                {keyWarning
                                    ? 'n8n messages receive the handover message until the property saves a working OpenAI key.'
                                    : 'The property has a saved OpenAI key ready for Chat API messages.'}
                            </CardDescription>
                        </div>
                        <StatusBadge badge={keyStatus} />
                    </CardHeader>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Connections</CardTitle>
                        <CardDescription>
                            Endpoint: <code className="font-mono text-xs">{apiUrl}</code>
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
                                        <TableHead>Last used</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {connections.length === 0 ? (
                                        <TableRow>
                                            <TableCell colSpan={4} className="text-center text-muted-foreground">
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
                                                <TableCell className="tabular-nums text-muted-foreground">
                                                    {conn.lastUsedAt ?? 'Never'}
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
                    <DialogDescription>
                        n8n can no longer send messages with this token. Past chats stay in Chat handovers.
                    </DialogDescription>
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
