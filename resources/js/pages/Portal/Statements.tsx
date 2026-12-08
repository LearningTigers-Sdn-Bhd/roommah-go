import { Link } from '@inertiajs/react';

import {
    InvoiceTable,
    PortalPagination,
    PortalStats,
    PortalTable,
    type BalanceSummary,
    type InvoiceRow,
} from '@/components/pms/company-portal/portal-tables';
import { ProofForm, ProofList, type Bank, type Proof } from '@/components/pms/company-portal/proofs';
import { ReportTable, type ReportSection } from '@/components/pms/reports/report-table';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';

type Payment = {
    id: number;
    number: string | null;
    received_on: string;
    amount: string;
    reference: string | null;
    slip_id: number | null;
};
type Statement = {
    from: string;
    to: string;
    openingBalance: string;
    closingBalance: string;
    sections: ReportSection[];
};

export default function Statements({
    summary,
    tab,
    statement,
    invoices,
    payments,
    proofs,
    banks,
    canUpload,
    page,
    next,
}: {
    summary: BalanceSummary;
    tab: 'statement' | 'invoices' | 'payments' | 'slips';
    statement?: Statement;
    invoices?: InvoiceRow[];
    payments?: Payment[];
    proofs?: Proof[];
    banks?: Bank[];
    canUpload?: boolean;
    page: number;
    next?: boolean;
}) {
    const { base, currency } = usePortalProperty();
    const root = base + '/statements';
    const range = statement ? `?from=${statement.from}&to=${statement.to}` : '';
    return (
        <PortalLayout title="Statements">
            <PortalStats
                items={[
                    ['Balance', `${currency} ${summary.balance}`],
                    ['Overdue', `${currency} ${summary.overdue}`],
                    ['Credit', `${currency} ${summary.credit}`],
                ]}
            />
            <nav aria-label="Statement sections" className="flex flex-wrap gap-1 border-b pb-2">
                {(
                    [
                        ['statement', 'Statement', ''],
                        ['invoices', 'Invoices', '/invoices'],
                        ['payments', 'Payments', '/payments'],
                        ['slips', 'Payment slips', '/slips'],
                    ] as const
                ).map(([key, label, suffix]) => (
                    <Link
                        key={key}
                        href={root + suffix}
                        aria-current={tab === key ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: tab === key ? 'secondary' : 'ghost' })}
                    >
                        {label}
                    </Link>
                ))}
            </nav>
            {statement && (
                <section className="flex flex-col gap-4">
                    <form method="get" action={root} className="flex flex-wrap items-end gap-3">
                        <label className="flex flex-col gap-1 text-sm">
                            From
                            <Input type="date" name="from" defaultValue={statement.from} />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            To
                            <Input type="date" name="to" defaultValue={statement.to} />
                        </label>
                        <Button type="submit" variant="outline">
                            Show statement
                        </Button>
                        <a href={root + '/pdf' + range} className={buttonVariants({ variant: 'outline' })}>
                            Download PDF
                        </a>
                    </form>
                    <p className="text-sm tabular-nums">
                        Opening balance {currency} {statement.openingBalance}
                    </p>
                    {statement.sections.map((section) => (
                        <ReportTable key={section.title} section={{ ...section, rows: section.rows ?? [] }} />
                    ))}
                </section>
            )}
            {tab === 'invoices' && <InvoiceTable invoices={invoices ?? []} base={base} currency={currency} />}
            {tab === 'payments' && (
                <PortalTable
                    columns={['Receipt', 'Received', `Amount (${currency})`, 'Reference', 'Payment slip']}
                    empty="No payments to show."
                    rows={(payments ?? []).map((payment) => ({
                        key: payment.id,
                        cells: [
                            payment.number ? (
                                <a
                                    href={`${root}/payments/${payment.id}/receipt`}
                                    className="text-primary hover:underline"
                                >
                                    {payment.number}
                                </a>
                            ) : (
                                '—'
                            ),
                            payment.received_on,
                            payment.amount,
                            payment.reference ?? '—',
                            payment.slip_id ? (
                                <a
                                    href={`${root}/payment-slips/${payment.slip_id}/file`}
                                    className="text-primary hover:underline"
                                >
                                    Download slip
                                </a>
                            ) : (
                                '—'
                            ),
                        ],
                    }))}
                />
            )}
            {tab === 'slips' && (
                <>
                    {canUpload && (
                        <ProofForm action={root + '/payment-slips'} banks={banks ?? []} currency={currency} />
                    )}
                    <ProofList proofs={proofs ?? []} action={root + '/payment-slips'} currency={currency} />
                </>
            )}
            <PortalPagination page={page} next={!!next} base={root + (tab === 'statement' ? range : '/' + tab)} />
        </PortalLayout>
    );
}
