import { Head, Link } from '@inertiajs/react';

import { RotateWebhookSecret, WebhookSecret, WebhookTest } from '@/components/pms/webhooks/endpoint-actions';
import { WebhookPagination, WebhookTabs } from '@/components/pms/webhooks/navigation';
import type { WebhookEndpoint, WebhookEvent, WebhookPage } from '@/components/pms/webhooks/types';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = { base: string; endpoints: WebhookPage<WebhookEndpoint>; events: WebhookEvent[] };

export default function Webhooks({ base, endpoints, events }: Props) {
    return (
        <AppLayout title="Webhooks">
            <Head title="Webhooks" />
            <div className="grid gap-4">
                <WebhookTabs base={base} active="endpoints" />
                <div className="flex justify-end">
                    <Link href={`${base}/create`} className={buttonVariants()}>
                        Add endpoint
                    </Link>
                </div>
                {endpoints.data.length === 0 && (
                    <p className="rounded-lg border p-6 text-center text-muted-foreground">No webhook endpoints yet.</p>
                )}
                {endpoints.data.map((endpoint) => {
                    const path = `${base}/endpoints/${endpoint.id}`;
                    return (
                        <Card key={endpoint.id}>
                            <CardHeader>
                                <div className="flex flex-wrap items-center gap-2">
                                    <CardTitle>{endpoint.name}</CardTitle>
                                    {endpoint.disabled_reason ? (
                                        <Badge variant="error">Disabled</Badge>
                                    ) : (
                                        <Badge variant={endpoint.is_active ? 'success' : 'secondary'}>
                                            {endpoint.is_active ? 'Active' : 'Off'}
                                        </Badge>
                                    )}
                                    {endpoint.is_active && endpoint.failing_since && (
                                        <Badge variant="warning">Failing</Badge>
                                    )}
                                </div>
                                <p className="break-all text-sm text-muted-foreground">{endpoint.url}</p>
                            </CardHeader>
                            <CardContent className="grid gap-3">
                                {endpoint.disabled_reason && (
                                    <p className="text-sm text-destructive-foreground">{endpoint.disabled_reason}</p>
                                )}
                                <p className="text-sm text-muted-foreground">
                                    {events
                                        .filter(({ value }) => endpoint.events?.some(({ event }) => event === value))
                                        .map(({ label }) => label)
                                        .join(', ')}
                                </p>
                                <div className="flex flex-wrap gap-2">
                                    <Link
                                        href={`${path}/edit`}
                                        className={buttonVariants({ variant: 'outline', size: 'sm' })}
                                    >
                                        Edit
                                    </Link>
                                    <WebhookTest path={path} endpoint={endpoint} events={events} />
                                    <Link
                                        href={`${base}/deliveries?endpoint=${endpoint.id}`}
                                        className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                    >
                                        View deliveries
                                    </Link>
                                    <RotateWebhookSecret path={path} />
                                </div>
                            </CardContent>
                        </Card>
                    );
                })}
                <WebhookPagination previous={endpoints.prev_page_url} next={endpoints.next_page_url} />
            </div>
            <WebhookSecret />
        </AppLayout>
    );
}
