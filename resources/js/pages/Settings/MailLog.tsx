import { Head, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type MailLogRow = {
    id: number;
    stayId: number | null;
    stayReference: string | null;
    recipientKind: string;
    emailType: string;
    status: string;
    queuedAt: string;
};

type Props = {
    logs: MailLogRow[];
    baseUrl: string;
};

export default function SettingsMailLog({ logs, baseUrl }: Props) {
    return (
        <AppLayout
            title="Mail log"
            actions={
                <Link
                    href={`${baseUrl}/settings/emails`}
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    Guest emails
                </Link>
            }
        >
            <Head title="Mail log" />

            <Card>
                <CardHeader>
                    <CardTitle>Recent email dispatches</CardTitle>
                    <CardDescription>
                        Every queued guest and staff email is recorded here without storing guest personal data.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {logs.length === 0 ? (
                        <p className="py-8 text-center text-sm text-muted-foreground">
                            No emails have been queued yet.
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Queued at</TableHead>
                                    <TableHead>Type</TableHead>
                                    <TableHead>Recipient</TableHead>
                                    <TableHead>Stay</TableHead>
                                    <TableHead>Status</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {logs.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell className="tabular-nums text-xs">{row.queuedAt}</TableCell>
                                        <TableCell className="font-mono text-xs">{row.emailType}</TableCell>
                                        <TableCell className="capitalize">{row.recipientKind}</TableCell>
                                        <TableCell className="font-mono text-xs">
                                            {row.stayReference ?? 'N/A'}
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant="outline" className="capitalize">
                                                {row.status}
                                            </Badge>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
