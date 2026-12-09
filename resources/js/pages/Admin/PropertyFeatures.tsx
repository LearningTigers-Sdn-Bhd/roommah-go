import { Form, Head, Link } from '@inertiajs/react';

import { AdminPropertyTabs } from '@/components/pms/admin/property-tabs';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type AiScopeRow = {
    scope: string;
    label: string;
    description: string;
    kind: string;
    allowed: boolean;
    enabled: boolean;
    adminOnly: boolean;
    updateUrl: string;
};

type AiAssistantAdmin = {
    keyStatus: BadgeData;
    scopes: AiScopeRow[];
    chatApiOn: boolean;
    chatApiConnections: number;
    chatApiUrl: string;
};

type Props = {
    code: string;
    name: string;
    features: { name: string; label: string; description: string; active: boolean }[];
    channelsActive: boolean;
    aiAssistant?: AiAssistantAdmin | null;
};

export default function PropertyFeatures({ code, name, features, channelsActive, aiAssistant }: Props) {
    return (
        <AppLayout title={`${name} · Features`}>
            <Head title={`${name} · Features`} />
            <div className="flex flex-wrap items-center gap-3">
                <AdminPropertyTabs code={code} channels={channelsActive} current="features" />
                {aiAssistant?.chatApiOn && (
                    <Link href={aiAssistant.chatApiUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Chat API ({aiAssistant.chatApiConnections} active)
                    </Link>
                )}
            </div>
            <Card>
                <CardContent className="flex flex-col gap-4">
                    {features.map((item) => (
                        <Form
                            key={item.name}
                            action={`/admin/properties/${code}/features/${item.name}`}
                            method="put"
                            transform={() => ({ active: !item.active })}
                            className="flex flex-wrap items-center justify-between gap-2 border-b pb-4 last:border-b-0 last:pb-0"
                        >
                            {({ processing }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <p className="font-medium">
                                            {item.label} · {item.active ? 'On' : 'Off'}
                                        </p>
                                        <p className="text-sm text-muted-foreground">{item.description}</p>
                                    </div>
                                    <Button
                                        variant="outline"
                                        type="submit"
                                        loading={processing}
                                        aria-label={`${item.active ? 'Disable' : 'Enable'} ${item.label}`}
                                    >
                                        {item.active ? 'Disable' : 'Enable'}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ))}
                </CardContent>
            </Card>

            {aiAssistant && (
                <Card>
                    <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-col gap-1">
                            <CardTitle>AI assistant scopes</CardTitle>
                            <CardDescription>
                                Allow each released place or capability for this property. Stopping keeps the
                                property&apos;s own switch.
                            </CardDescription>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <span className="text-muted-foreground">OpenAI key</span>
                            <StatusBadge badge={aiAssistant.keyStatus} />
                        </div>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {aiAssistant.scopes.map((row) => (
                            <Form
                                key={row.scope}
                                action={row.updateUrl}
                                method="put"
                                transform={() => ({ allowed: !row.allowed })}
                                className="flex flex-wrap items-center justify-between gap-2 border-b pb-4 last:border-b-0 last:pb-0"
                            >
                                {({ processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1">
                                            <p className="font-medium">
                                                {row.label} · {row.allowed ? 'Allowed' : 'Off'}
                                            </p>
                                            <p className="text-sm text-muted-foreground">{row.description}</p>
                                            {row.adminOnly && row.allowed && (
                                                <p className="text-xs text-muted-foreground">
                                                    {aiAssistant.chatApiConnections} active connections ·{' '}
                                                    <Link href={aiAssistant.chatApiUrl} className="underline">
                                                        Manage in Chat API
                                                    </Link>
                                                </p>
                                            )}
                                        </div>
                                        <Button
                                            variant="outline"
                                            type="submit"
                                            loading={processing}
                                            aria-label={`${row.allowed ? 'Stop' : 'Allow'} ${row.label}`}
                                        >
                                            {row.allowed ? 'Stop' : 'Allow'}
                                        </Button>
                                    </>
                                )}
                            </Form>
                        ))}
                    </CardContent>
                </Card>
            )}
        </AppLayout>
    );
}
