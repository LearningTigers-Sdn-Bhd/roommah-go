import { Form } from '@inertiajs/react';

import { AccountingNav } from '@/components/pms/accounting/accounting-nav';
import { CompanyBillingHistory, type BillingEntry } from '@/components/pms/accounting/company-billing-history';
import { FinanceFormErrors } from '@/components/pms/commissions/commission-fields';
import { formatInvoiceTime } from '@/components/pms/einvoice/einvoice-labels';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

const statuses = { pending: 'Pending', pushed: 'Pushed', failed: 'Needs attention', skipped: 'Skipped' } as const;

type Entry = {
    id: number;
    business_date: string;
    status: keyof typeof statuses;
    reference: string;
    external_id: string | null;
    attempts: number;
    last_error: string | null;
    pushed_at: string | null;
    sent_at: string | null;
};

export default function History({
    base,
    setupStatus,
    entries,
    enabled,
    billing,
    billingEnabled,
}: {
    base: string;
    setupStatus: string;
    entries: Entry[] | null;
    enabled: boolean;
    billing: BillingEntry[] | null;
    billingEnabled: boolean;
}) {
    return (
        <AppLayout title="Accounting">
            <AccountingNav base={base} active="history" status={setupStatus} />
            <h2 className="text-base font-semibold">Daily journals</h2>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Business date</TableHead>
                        <TableHead>Reference</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Attempts</TableHead>
                        <TableHead>Bukku ID</TableHead>
                        <TableHead>Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {!entries?.length && (
                        <TableRow>
                            <TableCell colSpan={6}>No journals have been processed.</TableCell>
                        </TableRow>
                    )}
                    {entries?.map((entry) => (
                        <TableRow key={entry.id}>
                            <TableCell>{entry.business_date}</TableCell>
                            <TableCell className="font-mono">{entry.reference}</TableCell>
                            <TableCell>
                                {statuses[entry.status]}
                                {entry.last_error && (
                                    <p className="max-w-sm whitespace-normal text-xs text-muted-foreground">
                                        {entry.last_error}
                                    </p>
                                )}
                                {entry.pushed_at && (
                                    <p className="text-xs text-muted-foreground">
                                        {formatInvoiceTime(entry.pushed_at)}
                                    </p>
                                )}
                            </TableCell>
                            <TableCell>{entry.attempts}</TableCell>
                            <TableCell>{entry.external_id ?? '—'}</TableCell>
                            <TableCell>
                                {entry.status === 'failed' && (
                                    <Form action={`${base}/syncs/${entry.id}/retries`} method="post">
                                        {({ errors, processing }) => (
                                            <>
                                                <Button
                                                    type="submit"
                                                    variant="outline"
                                                    size="sm"
                                                    disabled={processing || !enabled}
                                                >
                                                    {entry.sent_at ? 'Check in Bukku' : 'Push again'}
                                                </Button>
                                                <FinanceFormErrors errors={errors} />
                                            </>
                                        )}
                                    </Form>
                                )}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <CompanyBillingHistory base={base} entries={billing} enabled={billingEnabled} />
        </AppLayout>
    );
}
