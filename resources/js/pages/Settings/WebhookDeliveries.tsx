import { Form, Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { WebhookPagination, WebhookTabs } from '@/components/pms/webhooks/navigation';
import type {
    WebhookDelivery,
    WebhookEndpoint,
    WebhookEvent,
    WebhookPage,
    WebhookStatus,
} from '@/components/pms/webhooks/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    base: string;
    deliveries: WebhookPage<WebhookDelivery>;
    endpoints: WebhookEndpoint[];
    events: WebhookEvent[];
    statuses: WebhookStatus[];
    filters: { endpoint: number; event: string; status: string };
};

export default function WebhookDeliveries({ base, deliveries, endpoints, events, statuses, filters }: Props) {
    const endpointNames = new Map(endpoints.map(({ id, name }) => [id, name]));
    const labels = new Map(events.map(({ value, label }) => [value, label]));
    const badges = new Map(statuses.map((status) => [status.value, status]));

    return (
        <AppLayout title="Webhooks">
            <Head title="Webhook deliveries" />
            <div className="grid gap-4">
                <WebhookTabs base={base} active="deliveries" />
                <Form
                    action={`${base}/deliveries`}
                    method="get"
                    className="flex flex-wrap items-end gap-3"
                    key={JSON.stringify(filters)}
                >
                    {({ processing }) => (
                        <>
                            <DeliveryFilter
                                name="endpoint"
                                label="Endpoint"
                                selected={filters.endpoint ? String(filters.endpoint) : ''}
                                items={endpoints.map(({ id, name }) => ({ value: String(id), label: name }))}
                            />
                            <DeliveryFilter name="event" label="Event" selected={filters.event} items={events} />
                            <DeliveryFilter name="status" label="Status" selected={filters.status} items={statuses} />
                            <Button type="submit" variant="outline" loading={processing}>
                                Filter
                            </Button>
                        </>
                    )}
                </Form>
                <div className="rounded-lg border">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Event</TableHead>
                                <TableHead>Endpoint</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead className="text-right">Attempts</TableHead>
                                <TableHead>Created</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {deliveries.data.length === 0 && (
                                <TableRow>
                                    <TableCell colSpan={5} className="py-6 text-center text-muted-foreground">
                                        No deliveries found.
                                    </TableCell>
                                </TableRow>
                            )}
                            {deliveries.data.map((delivery) => {
                                const badge = badges.get(delivery.status);
                                return (
                                    <TableRow key={delivery.id}>
                                        <TableCell>
                                            <Link
                                                href={`${base}/deliveries/${delivery.id}`}
                                                className="font-medium underline-offset-4 hover:underline"
                                            >
                                                {labels.get(delivery.event) ?? delivery.event}
                                            </Link>
                                            {delivery.is_test && (
                                                <Badge variant="secondary" className="ms-2">
                                                    Test
                                                </Badge>
                                            )}
                                        </TableCell>
                                        <TableCell>{endpointNames.get(delivery.webhook_endpoint_id)}</TableCell>
                                        <TableCell>{badge ? <StatusBadge badge={badge} /> : delivery.status}</TableCell>
                                        <TableCell className="text-right tabular-nums">{delivery.attempts}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {new Date(delivery.created_at).toLocaleString()}
                                        </TableCell>
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                </div>
                <WebhookPagination previous={deliveries.prev_page_url} next={deliveries.next_page_url} />
            </div>
        </AppLayout>
    );
}

function DeliveryFilter({
    name,
    label,
    selected,
    items,
}: {
    name: string;
    label: string;
    selected: string;
    items: { value: string; label: string }[];
}) {
    const choices = [{ value: '', label: 'All' }, ...items];
    return (
        <div className="grid gap-2">
            <Label id={`webhook-filter-${name}`}>{label}</Label>
            <Select items={choices} name={name} defaultValue={selected}>
                <SelectTrigger aria-labelledby={`webhook-filter-${name}`}>
                    <SelectValue />
                </SelectTrigger>
                <SelectPopup>
                    {choices.map(({ value, label }) => (
                        <SelectItem key={value} value={value}>
                            {label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}
