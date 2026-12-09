import { Form, Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import type {
    WebhookAttempt,
    WebhookDelivery as Delivery,
    WebhookEndpoint,
    WebhookStatus,
} from '@/components/pms/webhooks/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    base: string;
    delivery: Delivery;
    endpoint: WebhookEndpoint;
    attempts: WebhookAttempt[];
    payload: Record<string, unknown>;
    status: WebhookStatus;
    canRetry: boolean;
};

export default function WebhookDelivery({ base, delivery, endpoint, attempts, payload, status, canRetry }: Props) {
    return (
        <AppLayout title="Webhook delivery">
            <Head title="Webhook delivery" />
            <div className="grid gap-4">
                <Link href={`${base}/deliveries`} className="text-sm underline">
                    Back to deliveries
                </Link>
                <Card>
                    <CardHeader>
                        <CardTitle>{delivery.event}</CardTitle>
                        <p className="text-sm text-muted-foreground">
                            {endpoint.name} · <code className="break-all">{delivery.event_id}</code>
                        </p>
                    </CardHeader>
                    <CardContent className="grid gap-3">
                        <div className="flex items-center gap-2">
                            <StatusBadge badge={status} />
                            {delivery.is_test && <Badge variant="secondary">Test</Badge>}
                        </div>
                        {delivery.error && <p className="text-sm text-muted-foreground">{delivery.error}</p>}
                        {delivery.next_attempt_at && (
                            <p className="text-sm text-muted-foreground">
                                Next attempt {new Date(delivery.next_attempt_at).toLocaleString()}
                            </p>
                        )}
                        {canRetry && (
                            <Form action={`${base}/deliveries/${delivery.id}/retries`} method="post">
                                {({ processing, errors }) => (
                                    <div className="grid justify-items-start gap-2">
                                        <Button type="submit" loading={processing}>
                                            Retry now
                                        </Button>
                                        {errors.retry && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors.retry}
                                            </p>
                                        )}
                                    </div>
                                )}
                            </Form>
                        )}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Attempts</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Attempt</TableHead>
                                    <TableHead>Time</TableHead>
                                    <TableHead>Result</TableHead>
                                    <TableHead className="text-right">Duration</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {attempts.length === 0 && (
                                    <TableRow>
                                        <TableCell colSpan={4}>No attempts yet.</TableCell>
                                    </TableRow>
                                )}
                                {attempts.map((attempt) => (
                                    <TableRow key={attempt.id}>
                                        <TableCell className="tabular-nums">{attempt.attempt}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {new Date(attempt.attempted_at).toLocaleString()}
                                        </TableCell>
                                        <TableCell>{attempt.error ?? `HTTP ${attempt.response_status}`}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {attempt.duration_ms} ms
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Payload</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <pre className="max-h-96 overflow-auto rounded-md border p-3 text-xs">
                            {JSON.stringify(payload, null, 2)}
                        </pre>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
