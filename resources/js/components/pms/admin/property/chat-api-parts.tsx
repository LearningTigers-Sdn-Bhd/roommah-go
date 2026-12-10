import { Form } from '@inertiajs/react';
import { Check, Copy, KeyRound, Plug, Unplug } from 'lucide-react';
import { useState } from 'react';

import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { ConfirmDialog } from '@/components/pms/confirm-dialog';
import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import type { BadgeData } from '@/types/pms';

export type ConnectionRow = {
    id: number;
    name: string;
    status: BadgeData;
    revokedAt: string | null;
    revokeUrl: string;
};

function CopyButton({ text, label }: { text: string; label: string }) {
    const [copied, setCopied] = useState(false);
    return (
        <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={async () => {
                try {
                    await navigator.clipboard.writeText(text);
                    setCopied(true);
                    window.setTimeout(() => setCopied(false), 2000);
                } catch {
                    setCopied(false);
                }
            }}
        >
            {copied ? <Check /> : <Copy />}
            {copied ? 'Copied' : label}
        </Button>
    );
}

// Shown once, right after a connection is created. The token cannot be read again.
export function TokenPanel({ token }: { token: string }) {
    return (
        <section
            aria-label="New connection token"
            className="grid gap-3 rounded-xl border border-success/40 bg-success/5 p-4 sm:p-5"
        >
            <div className="flex items-start gap-3">
                <span className="grid size-9 shrink-0 place-items-center rounded-full bg-success/15 text-success">
                    <KeyRound aria-hidden className="size-4.5" />
                </span>
                <div className="grid gap-0.5">
                    <h2 className="font-semibold">Connection created</h2>
                    <p className="text-sm text-muted-foreground">
                        Copy this bearer token now. It will not be shown again.
                    </p>
                </div>
            </div>
            <div className="flex flex-wrap items-center gap-3 rounded-lg border bg-card p-3">
                <code className="min-w-0 flex-1 font-mono text-xs break-all">{token}</code>
                <CopyButton text={token} label="Copy token" />
            </div>
        </section>
    );
}

export function ConnectionsSection({ connections, storeUrl }: { connections: ConnectionRow[]; storeUrl: string }) {
    const [revoking, setRevoking] = useState<ConnectionRow | null>(null);
    return (
        <PageSection
            title="Connections"
            note="Each connection has its own token for sending messages from WhatsApp or another tool."
        >
            <Form
                action={storeUrl}
                method="post"
                resetOnSuccess
                className="grid gap-3 rounded-xl border bg-card p-4 shadow-xs/5 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end sm:p-5"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-1.5">
                            <Label htmlFor="connection-name">Connection name</Label>
                            <Input
                                id="connection-name"
                                name="name"
                                maxLength={100}
                                placeholder="n8n – WhatsApp"
                                required
                            />
                            {errors.name && <p className="text-sm text-destructive">{errors.name}</p>}
                        </div>
                        <Button type="submit" size="lg" className="sm:h-10" loading={processing}>
                            Add connection
                        </Button>
                    </>
                )}
            </Form>
            {connections.length === 0 ? (
                <EmptyState
                    icon={Plug}
                    title="No connections yet"
                    description="Add a connection above, then copy its token into n8n or another tool so guest messages reach this property's assistant."
                />
            ) : (
                <ul className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                    {connections.map((conn) => (
                        <li key={conn.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3.5 sm:px-5">
                            <span
                                aria-hidden
                                className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary"
                            >
                                <Plug className="size-4.5" />
                            </span>
                            <span className="min-w-0 flex-1 truncate font-medium">{conn.name}</span>
                            <PropertyStatusDot badge={conn.status} />
                            {conn.revokedAt === null && (
                                <Button variant="outline" onClick={() => setRevoking(conn)}>
                                    Revoke
                                </Button>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            <ConfirmDialog
                open={revoking !== null}
                onOpenChange={(open) => !open && setRevoking(null)}
                icon={Unplug}
                tone="danger"
                title={`Revoke ${revoking?.name ?? 'this connection'}?`}
                description="Its bearer token stops working straight away. Any tool using it will no longer reach the assistant."
                action={revoking?.revokeUrl ?? ''}
                method="delete"
                confirmLabel="Revoke"
                destructive
                onSuccess={() => setRevoking(null)}
            />
        </PageSection>
    );
}

export function SendMessageExample({ messageUrl, keyStatus }: { messageUrl: string; keyStatus: BadgeData }) {
    const example = `POST ${messageUrl}
Authorization: Bearer <connection token>
Content-Type: application/json
Idempotency-Key: <message ID>

{"channel":"whatsapp","thread":"60123456789@c.us","message":"When is check-in?","guest_name":"Aisha"}

200 {"thread_id":"…","reply":"…","escalated":false}`;
    return (
        <div className="grid min-w-0 gap-6">
            <PageSection title="OpenAI key" note="The assistant answers with the property's own key.">
                <div className="flex items-center justify-between gap-3 rounded-xl border bg-card p-4 shadow-xs/5">
                    <span className="text-sm font-medium">Property key</span>
                    <PropertyStatusDot badge={keyStatus} pill compact />
                </div>
            </PageSection>
            <PageSection
                title="Send a message"
                note="Use the same thread reference for every message in a conversation. Reuse the idempotency key when you retry."
                action={<CopyButton text={example} label="Copy example" />}
            >
                <pre className="overflow-x-auto rounded-xl border bg-muted/50 p-4 font-mono text-xs leading-relaxed">
                    {example}
                </pre>
            </PageSection>
        </div>
    );
}
