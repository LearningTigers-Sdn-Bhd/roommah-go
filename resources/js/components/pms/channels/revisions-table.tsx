import { Form, Link } from '@inertiajs/react';
import { Inbox } from 'lucide-react';

import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';
import { Button, buttonVariants } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type Revision = {
    id: number;
    externalBookingId: string;
    revisionId: string;
    kind: string;
    acknowledgedAt: string | null;
    stayUrl: string;
    error: string | null;
    retryUrl: string;
};

export function RevisionsTable({
    revisions,
    admin,
    canManage,
}: {
    revisions: Revision[];
    admin: boolean;
    canManage: boolean;
}) {
    return (
        <PageSection title="Recent OTA bookings" note="The latest booking changes received from your channels.">
            {revisions.length === 0 ? (
                <EmptyState
                    icon={Inbox}
                    title="No bookings received yet"
                    description="When a guest books or changes a stay on a connected channel, it appears here and is saved to the property automatically."
                />
            ) : (
                <div className="overflow-hidden rounded-xl border bg-card shadow-xs/5">
                    <Table>
                        <TableHeader className="bg-muted/40">
                            <TableRow>
                                <TableHead>Booking</TableHead>
                                <TableHead>Kind</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead className="text-right">
                                    <span className="sr-only">Action</span>
                                </TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {revisions.map((rev) => {
                                const status = rev.error
                                    ? { label: rev.error, dot: 'bg-destructive' }
                                    : rev.acknowledgedAt
                                      ? { label: 'Saved and acknowledged', dot: 'bg-success' }
                                      : { label: 'Pending', dot: 'bg-warning' };
                                return (
                                    <TableRow key={rev.id}>
                                        <TableCell className="font-mono text-xs">{rev.externalBookingId}</TableCell>
                                        <TableCell className="capitalize">{rev.kind}</TableCell>
                                        <TableCell>
                                            <span className="inline-flex items-center gap-1.5">
                                                <span
                                                    aria-hidden
                                                    className={'size-2 shrink-0 rounded-full ' + status.dot}
                                                />
                                                {status.label}
                                            </span>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {rev.stayUrl && !admin ? (
                                                <Link
                                                    href={rev.stayUrl}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    View stay
                                                </Link>
                                            ) : canManage && !rev.stayUrl ? (
                                                <Form action={rev.retryUrl} method="post">
                                                    {({ processing }) => (
                                                        <Button type="submit" size="sm" loading={processing}>
                                                            Retry
                                                        </Button>
                                                    )}
                                                </Form>
                                            ) : null}
                                        </TableCell>
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                </div>
            )}
        </PageSection>
    );
}
