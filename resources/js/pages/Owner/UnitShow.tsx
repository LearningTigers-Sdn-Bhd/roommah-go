import { Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { OwnerLayout } from '@/layouts/owner-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    propertyCode: string;
    unit: {
        unitId: number;
        unitName: string;
        unitTypeName: string;
        currency: string;
        showAmounts: boolean;
        periods: { since: string; until: string | null; sharePercent: string; managementFeePercent: string }[];
        upcoming: {
            stayId: number;
            firstNight: string;
            lastNight: string;
            nights: number;
            guests: string;
            status: BadgeData;
            amount: string | null;
        }[];
    };
};

export default function OwnerUnitShow({ propertyCode, unit }: Props) {
    const base = `/owner/${propertyCode}`;
    return (
        <OwnerLayout
            title={`${unit.unitName} · ${unit.unitTypeName}`}
            actions={
                <Link href={base} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    <ArrowLeft className="size-3.5" aria-hidden="true" />
                    Back to dashboard
                </Link>
            }
        >
            <Head title={`Unit ${unit.unitName}`} />

            <Card>
                <CardHeader>
                    <CardTitle>Ownership terms</CardTitle>
                    <CardDescription>Your ownership dates, share, and management fee for this unit.</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-2 text-sm tabular-nums">
                    {unit.periods.map((p, idx) => (
                        <div key={idx} className="flex flex-wrap justify-between gap-2 rounded-lg border px-4 py-2.5">
                            <span>
                                {p.since} → {p.until ?? 'Present'}
                            </span>
                            <span>
                                Share {p.sharePercent}% · Management fee {p.managementFeePercent}%
                            </span>
                        </div>
                    ))}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Upcoming stays</CardTitle>
                </CardHeader>
                <CardContent>
                    {unit.upcoming.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No upcoming stays for this unit.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Owned nights</TableHead>
                                    <TableHead>Guests</TableHead>
                                    <TableHead>Status</TableHead>
                                    {unit.showAmounts && (
                                        <TableHead className="text-right">Amount ({unit.currency})</TableHead>
                                    )}
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {unit.upcoming.map((s) => (
                                    <TableRow key={s.stayId}>
                                        <TableCell className="tabular-nums">
                                            <Link href={`${base}/stays/${s.stayId}`} className="underline">
                                                {s.firstNight} → {s.lastNight} ({s.nights})
                                            </Link>
                                        </TableCell>
                                        <TableCell>{s.guests}</TableCell>
                                        <TableCell>
                                            <StatusBadge badge={s.status} />
                                        </TableCell>
                                        {unit.showAmounts && (
                                            <TableCell className="text-right tabular-nums">{s.amount ?? '—'}</TableCell>
                                        )}
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
