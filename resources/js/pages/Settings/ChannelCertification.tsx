import { Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type CheckItem = {
    key: string;
    title: string;
    area: string;
    passed: boolean;
    detail: string;
    taskId?: string;
};

type Props = {
    checks: CheckItem[];
    channelsUrl: string;
};

export default function ChannelCertification({ checks, channelsUrl }: Props) {
    const passedCount = checks.filter((c) => c.passed).length;

    return (
        <AppLayout
            title="Channex certification checklist"
            actions={
                <Link href={channelsUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    Back to channels
                </Link>
            }
        >
            <Head title="Channex certification checklist" />
            <Card>
                <CardHeader>
                    <CardTitle className="tabular-nums">
                        Live readiness: {passedCount} / {checks.length} passed
                    </CardTitle>
                    <CardDescription>
                        Derived directly from real outbox pushes, task IDs, acknowledged booking revisions, and Airbnb
                        connection status.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Area</TableHead>
                                <TableHead>Check</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Task ID</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {checks.map((item) => (
                                <TableRow key={item.key}>
                                    <TableCell className="text-xs text-muted-foreground">{item.area}</TableCell>
                                    <TableCell>
                                        <div className="font-medium">{item.title}</div>
                                        <div className="text-xs text-muted-foreground">{item.detail}</div>
                                    </TableCell>
                                    <TableCell>
                                        <StatusBadge
                                            badge={{
                                                value: item.passed ? 'passed' : 'pending',
                                                label: item.passed ? 'Passed' : 'Pending',
                                                tone: item.passed ? 'success' : 'warning',
                                            }}
                                        />
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">{item.taskId || '—'}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
