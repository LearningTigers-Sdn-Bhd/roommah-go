import { Form } from '@inertiajs/react';

import { FinanceFormErrors } from '@/components/pms/commissions/commission-fields';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type BillingEntry = {
    id: number;
    number: string;
    kind_label: string;
    status: 'pending' | 'pushed' | 'failed' | 'voided';
    status_label: string;
    attempts: number;
    external_id: string | null;
    error: string | null;
};

export function CompanyBillingHistory({
    base,
    entries,
    enabled,
}: {
    base: string;
    entries: BillingEntry[] | null;
    enabled: boolean;
}) {
    return (
        <section className="grid gap-3" aria-labelledby="company-billing-heading">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 className="text-base font-semibold" id="company-billing-heading">
                        Company billing
                    </h2>
                    {!enabled && (
                        <p className="text-sm text-muted-foreground">
                            Enable company billing on the Connection tab to sync documents.
                        </p>
                    )}
                </div>
                <Form action={`${base}/billing-sync`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <Button type="submit" variant="outline" disabled={!enabled || processing}>
                                {processing ? 'Syncing…' : 'Sync now'}
                            </Button>
                            <FinanceFormErrors errors={errors} />
                        </>
                    )}
                </Form>
            </div>
            <Table aria-labelledby="company-billing-heading">
                <TableHeader>
                    <TableRow>
                        <TableHead>Reference</TableHead>
                        <TableHead>Document</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead className="text-right">Attempts</TableHead>
                        <TableHead>Bukku ID</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {!entries?.length && (
                        <TableRow>
                            <TableCell colSpan={5}>No company billing documents have been processed.</TableCell>
                        </TableRow>
                    )}
                    {entries?.map((entry) => (
                        <TableRow key={entry.id}>
                            <TableCell className="font-mono">{entry.number}</TableCell>
                            <TableCell>{entry.kind_label}</TableCell>
                            <TableCell>
                                <Badge
                                    variant={
                                        entry.status === 'failed'
                                            ? 'error'
                                            : entry.status === 'pushed'
                                              ? 'success'
                                              : 'secondary'
                                    }
                                >
                                    {entry.status_label}
                                </Badge>
                                {entry.error && (
                                    <p className="mt-1 text-sm whitespace-normal text-destructive">{entry.error}</p>
                                )}
                            </TableCell>
                            <TableCell className="text-right tabular-nums">{entry.attempts}</TableCell>
                            <TableCell className="font-mono">{entry.external_id ?? '—'}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </section>
    );
}
