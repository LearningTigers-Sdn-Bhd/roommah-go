import { Form, Link } from '@inertiajs/react';

import {
    FinanceSelect,
    formatMoney,
    type Voucher,
    voucherStatuses,
} from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = { vouchers: Voucher[] | null; base: string; admin: boolean; status?: string; currency?: string };

export default function Vouchers({ vouchers, base, admin, status, currency }: Props) {
    return (
        <AppLayout title="Payout vouchers">
            <Link href={base.slice(0, -'/vouchers'.length)} className="text-sm underline">
                {admin ? 'Commissions' : 'Payouts'}
            </Link>
            {admin && (
                <Form action={base} method="get" className="flex items-end gap-3">
                    <FinanceSelect label="Status" name="status" defaultValue={status}>
                        <option value="">All statuses</option>
                        {Object.entries(voucherStatuses).map(([value, label]) => (
                            <option value={value} key={value}>
                                {label}
                            </option>
                        ))}
                    </FinanceSelect>
                    <Button type="submit" variant="outline">
                        Filter
                    </Button>
                </Form>
            )}
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Voucher</TableHead>
                        {admin && <TableHead>Property</TableHead>}
                        <TableHead>Period</TableHead>
                        <TableHead>Due</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead className="text-right">Amount</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {!vouchers?.length && (
                        <TableRow>
                            <TableCell colSpan={admin ? 6 : 5}>No vouchers found.</TableCell>
                        </TableRow>
                    )}
                    {vouchers?.map((v) => (
                        <TableRow key={v.id}>
                            <TableCell>
                                <Link className="underline" href={`${base}/${v.id}`}>
                                    {v.number}
                                </Link>
                            </TableCell>
                            {admin && <TableCell>{v.property_code}</TableCell>}
                            <TableCell>
                                {v.period_start} – {v.period_end}
                            </TableCell>
                            <TableCell>{v.due_on}</TableCell>
                            <TableCell>{voucherStatuses[v.status]}</TableCell>
                            <TableCell className="text-right tabular-nums">{formatMoney(v.amount, currency)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
