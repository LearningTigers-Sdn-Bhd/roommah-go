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
    stay: {
        stayId: number;
        unitName: string;
        unitTypeName: string;
        firstNight: string;
        lastNight: string;
        nightsCount: number;
        guests: string;
        status: BadgeData;
        source: string | null;
        showAmounts: boolean;
        currency: string;
        totalAmount: string | null;
        nights: { date: string; unitName: string; sharePercent: string; amount: string | null }[];
    };
};

export default function OwnerStayShow({ propertyCode, stay }: Props) {
    return (
        <OwnerLayout
            title={`Stay · ${stay.unitName}`}
            actions={
                <Link
                    href={`/owner/${propertyCode}/stays`}
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    <ArrowLeft className="size-3.5" aria-hidden="true" />
                    Back to stays
                </Link>
            }
        >
            <Head title={`Stay · ${stay.unitName}`} />

            <Card>
                <CardHeader>
                    <div className="flex items-center justify-between gap-4">
                        <div>
                            <CardTitle>
                                {stay.unitName} · {stay.unitTypeName}
                            </CardTitle>
                            <CardDescription className="tabular-nums">
                                {stay.firstNight} → {stay.lastNight} ({stay.nightsCount}{' '}
                                {stay.nightsCount === 1 ? 'night' : 'nights'}) · {stay.guests}
                                {stay.source ? ` · ${stay.source}` : ''}
                            </CardDescription>
                        </div>
                        <StatusBadge badge={stay.status} />
                    </div>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Night</TableHead>
                                <TableHead>Unit</TableHead>
                                <TableHead className="text-right">Your share</TableHead>
                                {stay.showAmounts && (
                                    <TableHead className="text-right">Amount ({stay.currency})</TableHead>
                                )}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {stay.nights.map((n) => (
                                <TableRow key={n.date}>
                                    <TableCell className="tabular-nums">{n.date}</TableCell>
                                    <TableCell>{n.unitName}</TableCell>
                                    <TableCell className="text-right tabular-nums">{n.sharePercent}%</TableCell>
                                    {stay.showAmounts && (
                                        <TableCell className="text-right tabular-nums">{n.amount ?? '—'}</TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                    {stay.showAmounts && stay.totalAmount && (
                        <div className="mt-4 flex justify-end text-sm font-semibold tabular-nums">
                            Total ({stay.currency}): {stay.totalAmount}
                        </div>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
