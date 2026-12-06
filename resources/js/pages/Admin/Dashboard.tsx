import { Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

const statuses: Record<string, BadgeData> = {
    onboarding: { value: 'onboarding', label: 'Onboarding', tone: 'info' },
    pending_approval: { value: 'pending_approval', label: 'Pending approval', tone: 'warning' },
    live: { value: 'live', label: 'Live', tone: 'success' },
    rejected: { value: 'rejected', label: 'Sent back', tone: 'danger' },
    suspended: { value: 'suspended', label: 'Suspended', tone: 'danger' },
};

type Summary = {
    statuses: { status: string; count: number }[];
    recent: { code: string; name: string; status: string; changed_at: string }[];
    growth: { month: string; signups: number; live: number }[];
    commissions: { month: string; service: string; currency: string; total: string }[];
    payouts: { currency: string; due_on: string; amount: string }[];
};

type Props = {
    todo?: { label: string; href: string; count: number }[];
    summary?: Summary;
};

export default function Dashboard({ todo, summary }: Props) {
    return (
        <AppLayout title="Dashboard">
            <Head title="Platform dashboard" />
            <div className="grid items-start gap-4 lg:grid-cols-3">
                <Card>
                    <CardHeader>
                        <CardTitle>Properties</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {!summary && <p role="status">Loading properties…</p>}
                        {summary?.statuses.map(({ status, count }) => (
                            <Link
                                key={status}
                                href={`/admin/properties?status=${status}`}
                                className="flex items-center justify-between gap-2 rounded-md border px-3 py-2 tabular-nums"
                            >
                                <StatusBadge badge={statuses[status]} />
                                <span>{count}</span>
                            </Link>
                        ))}
                        {summary?.statuses.length === 0 && <p>No properties yet.</p>}
                    </CardContent>
                </Card>
                <Card className="lg:col-span-2">
                    <CardHeader>
                        <CardTitle>Needs attention</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {!todo && <p role="status">Loading tasks…</p>}
                        {todo?.length === 0 && <p>Nothing needs you right now.</p>}
                        {todo?.map(({ label, href, count }) => (
                            <Link
                                key={label}
                                href={href}
                                className="flex justify-between gap-3 rounded-md border px-3 py-2 tabular-nums"
                            >
                                <span>{label}</span>
                                <span>{count}</span>
                            </Link>
                        ))}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Growth</CardTitle>
                    </CardHeader>
                    <CardContent>
                        {!summary && <p role="status">Loading growth…</p>}
                        {summary && (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Month</TableHead>
                                        <TableHead>Sign-ups</TableHead>
                                        <TableHead>Go-lives</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {summary.growth.map((row) => (
                                        <TableRow key={row.month}>
                                            <TableCell>{row.month}</TableCell>
                                            <TableCell className="tabular-nums">{row.signups}</TableCell>
                                            <TableCell className="tabular-nums">{row.live}</TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>
                            <Link href="/admin/commissions">Commission revenue</Link>
                        </CardTitle>
                    </CardHeader>
                    <CardContent>
                        {!summary && <p role="status">Loading revenue…</p>}
                        {summary?.commissions.length === 0 && <p>No commission revenue in the last six months.</p>}
                        {summary && summary.commissions.length > 0 && (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Month</TableHead>
                                        <TableHead>Service</TableHead>
                                        <TableHead>Amount</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {summary.commissions.map((row) => (
                                        <TableRow key={`${row.month}-${row.service}-${row.currency}`}>
                                            <TableCell>{row.month}</TableCell>
                                            <TableCell>{row.service.replaceAll('_', ' ')}</TableCell>
                                            <TableCell className="tabular-nums">
                                                {row.currency} {row.total}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>
                            <Link href="/admin/commissions/vouchers">Next payout</Link>
                        </CardTitle>
                    </CardHeader>
                    <CardContent>
                        {!summary && <p role="status">Loading payouts…</p>}
                        {summary?.payouts.length === 0 && <p>No pending payout vouchers.</p>}
                        {summary?.payouts.map((row) => (
                            <p key={row.currency} className="tabular-nums">
                                {row.currency} {row.amount} · {row.due_on}
                            </p>
                        ))}
                    </CardContent>
                </Card>
            </div>
            <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                    <CardTitle>Recent properties</CardTitle>
                    <Link href="/admin/properties" className="text-sm underline">
                        View all
                    </Link>
                </CardHeader>
                <CardContent>
                    {!summary && <p role="status">Loading recent properties…</p>}
                    {summary?.recent.length === 0 && <p>No properties yet.</p>}
                    {summary && summary.recent.length > 0 && (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Code</TableHead>
                                    <TableHead>Property</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>Updated</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {summary.recent.map((row) => (
                                    <TableRow key={row.code}>
                                        <TableCell className="font-mono">{row.code}</TableCell>
                                        <TableCell>
                                            <Link href={`/admin/properties?search=${row.code}`} className="underline">
                                                {row.name}
                                            </Link>
                                        </TableCell>
                                        <TableCell>
                                            <StatusBadge badge={statuses[row.status]} />
                                        </TableCell>
                                        <TableCell className="tabular-nums">
                                            {new Date(row.changed_at).toLocaleDateString('en-MY', {
                                                timeZone: 'Asia/Kuala_Lumpur',
                                            })}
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
