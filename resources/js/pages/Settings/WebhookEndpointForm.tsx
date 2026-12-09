import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { WebhookEndpoint, WebhookEvent } from '@/components/pms/webhooks/types';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = { base: string; action: string; endpoint: WebhookEndpoint | null; events: WebhookEvent[] };

export default function WebhookEndpointForm({ base, action, endpoint, events }: Props) {
    const form = useForm({
        name: endpoint?.name ?? '',
        url: endpoint?.url ?? '',
        is_active: endpoint?.is_active ?? false,
        events: endpoint?.events?.map(({ event }) => event) ?? [],
    });
    const title = endpoint ? 'Edit webhook endpoint' : 'Add webhook endpoint';
    const groups = Object.groupBy(events, ({ group }) => group);
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.submit(endpoint ? 'put' : 'post', action);
    }

    return (
        <AppLayout title={title}>
            <Head title={title} />
            <Card className="max-w-3xl">
                <CardHeader>
                    <CardTitle>Endpoint details</CardTitle>
                </CardHeader>
                <CardContent>
                    <form className="flex flex-col gap-5" onSubmit={submit}>
                        <div className="grid gap-2">
                            <Label htmlFor="webhook-name">Name</Label>
                            <Input
                                id="webhook-name"
                                required
                                maxLength={120}
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                            {form.errors.name && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {form.errors.name}
                                </p>
                            )}
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="webhook-url">Public HTTPS URL</Label>
                            <Input
                                id="webhook-url"
                                type="url"
                                required
                                maxLength={2048}
                                value={form.data.url}
                                onChange={(event) => form.setData('url', event.target.value)}
                                placeholder="https://example.com/webhooks"
                            />
                            {form.errors.url && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {form.errors.url}
                                </p>
                            )}
                        </div>
                        <Label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={form.data.is_active}
                                onChange={(event) => form.setData('is_active', event.target.checked)}
                            />
                            {endpoint?.disabled_reason ? 'Reactivate endpoint' : 'Send live events'}
                        </Label>
                        {endpoint?.disabled_reason && (
                            <p className="text-sm text-warning-foreground">{endpoint.disabled_reason}</p>
                        )}
                        <fieldset className="grid gap-3">
                            <legend className="mb-2 text-sm font-medium">Subscribed events</legend>
                            <div className="grid gap-4 sm:grid-cols-2">
                                {Object.entries(groups).map(([group, options]) => (
                                    <fieldset key={group} className="grid content-start gap-2 rounded-lg border p-3">
                                        <legend className="px-1 text-xs font-medium text-muted-foreground">
                                            {group}
                                        </legend>
                                        {options?.map(({ value, label }) => (
                                            <Label key={value} className="flex items-center gap-2">
                                                <input
                                                    type="checkbox"
                                                    checked={form.data.events.includes(value)}
                                                    onChange={(event) =>
                                                        form.setData(
                                                            'events',
                                                            event.target.checked
                                                                ? [...form.data.events, value]
                                                                : form.data.events.filter(
                                                                      (current) => current !== value,
                                                                  ),
                                                        )
                                                    }
                                                />
                                                {label}
                                            </Label>
                                        ))}
                                    </fieldset>
                                ))}
                            </div>
                            {form.errors.events && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {form.errors.events}
                                </p>
                            )}
                        </fieldset>
                        <div className="flex flex-wrap gap-2">
                            <Button type="submit" loading={form.processing}>
                                Save endpoint
                            </Button>
                            <Link href={base} className={buttonVariants({ variant: 'outline' })}>
                                Cancel
                            </Link>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
