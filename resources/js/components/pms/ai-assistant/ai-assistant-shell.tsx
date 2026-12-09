import { Form, Link } from '@inertiajs/react';
import { AlertTriangle, KeyRound, Sparkles } from 'lucide-react';
import type { ReactNode } from 'react';

import type { AiAssistantStatus, AiAssistantTab } from '@/components/pms/ai-assistant/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

const tabs: { id: AiAssistantTab; label: string; suffix: string }[] = [
    { id: 'general', label: 'General', suffix: '' },
    { id: 'places', label: 'Places', suffix: '/places' },
    { id: 'capabilities', label: 'Capabilities', suffix: '/capabilities' },
    { id: 'usage', label: 'Usage', suffix: '/usage' },
];

export function AiAssistantShell({
    base,
    activeTab,
    status,
    children,
}: {
    base: string;
    activeTab: AiAssistantTab;
    status: AiAssistantStatus;
    children: ReactNode;
}) {
    return (
        <AppLayout title="AI assistant">
            <nav aria-label="AI assistant settings" className="flex flex-wrap gap-1 border-b pb-3">
                {tabs.map((tab) => {
                    const active = tab.id === activeTab;
                    return (
                        <Link
                            key={tab.id}
                            href={`${base}${tab.suffix}`}
                            aria-current={active ? 'page' : undefined}
                            className={buttonVariants({ size: 'sm', variant: active ? 'secondary' : 'ghost' })}
                        >
                            {tab.label}
                        </Link>
                    );
                })}
            </nav>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
                <div className="min-w-0">{children}</div>
                <AiStatusRail base={base} activeTab={activeTab} status={status} />
            </div>
        </AppLayout>
    );
}

function AiStatusRail({
    base,
    activeTab,
    status,
}: {
    base: string;
    activeTab: AiAssistantTab;
    status: AiAssistantStatus;
}) {
    const needsAttention = !status.hasKey || status.keyStatus.value === 'failing';
    const progressWidth = status.capPercent !== null ? Math.min(100, Math.max(0, status.capPercent)) : 0;

    return (
        <aside className="flex flex-col gap-4">
            {needsAttention && (
                <div
                    role="alert"
                    className="flex flex-col gap-2 rounded-xl border border-warning/40 bg-warning/10 p-4 text-sm"
                >
                    <div className="flex items-center gap-2 font-medium">
                        <AlertTriangle className="size-4 shrink-0 text-warning" aria-hidden="true" />
                        <span>{status.hasKey ? 'OpenAI refused this key' : 'No OpenAI key saved'}</span>
                    </div>
                    <p className="text-muted-foreground">
                        {status.hasKey
                            ? 'Guests receive your handover message until you fix the key and test it again.'
                            : 'Save your OpenAI key before turning on any assistant place.'}
                    </p>
                    {activeTab !== 'general' && (
                        <Link href={base} className="font-medium underline">
                            Open General settings
                        </Link>
                    )}
                </div>
            )}

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                        <Sparkles className="size-4 text-primary" aria-hidden="true" />
                        Assistant status
                    </CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-4 text-sm">
                    <div className="flex items-center justify-between gap-2">
                        <span className="text-muted-foreground">OpenAI key</span>
                        <StatusBadge badge={status.keyStatus} />
                    </div>
                    {status.hasKey && (
                        <div className="flex items-center justify-between gap-2">
                            <span className="text-muted-foreground">Saved key</span>
                            <span className="font-mono text-xs">{status.maskedKey}</span>
                        </div>
                    )}
                    <div className="flex items-center justify-between gap-2">
                        <span className="text-muted-foreground">Places active</span>
                        <span className="font-medium tabular-nums">
                            {status.placesOn} / {status.placesTotal}
                        </span>
                    </div>
                    {status.chatApiAllowed && (
                        <div className="flex items-center justify-between gap-2 border-t pt-3">
                            <span className="text-muted-foreground">Chat API (Roommah)</span>
                            <span className="font-medium tabular-nums">{status.chatApiConnections} active</span>
                        </div>
                    )}
                    <div className="flex flex-col gap-2 border-t pt-3">
                        <div className="flex items-center justify-between gap-2">
                            <span className="text-muted-foreground">This month (est.)</span>
                            <span className="font-medium tabular-nums">
                                US$ {status.spentUsd}
                                {status.capUsd ? ` / ${status.capUsd}` : ''}
                            </span>
                        </div>
                        {status.capPercent !== null && (
                            <div className="flex flex-col gap-1">
                                <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
                                    <div
                                        className="h-full rounded-full bg-primary transition-all"
                                        style={{ width: `${progressWidth}%` }}
                                    />
                                </div>
                                <span className="text-xs text-muted-foreground tabular-nums">
                                    {status.capPercent}% of monthly cap used
                                </span>
                            </div>
                        )}
                    </div>
                    {status.hasKey && (
                        <Form action={`${base}/key/test`} method="post" options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <Button
                                    type="submit"
                                    variant="outline"
                                    size="sm"
                                    className="w-full"
                                    loading={processing}
                                >
                                    <KeyRound className="size-3.5" aria-hidden="true" />
                                    Test key
                                </Button>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
        </aside>
    );
}
