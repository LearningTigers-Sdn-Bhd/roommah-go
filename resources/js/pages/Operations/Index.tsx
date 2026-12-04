import { Form, Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type OperationRow = {
    id: number;
    reference: string;
    guestName: string;
    guestPhone: string | null;
    unitName: string;
    unitTypeName: string;
    unitCleaning: string;
    arrivalDate: string;
    departureDate: string;
    nights: number;
    adults: number;
    children: number;
    status: BadgeData;
    folioBalance: string;
    overdue: boolean;
    canCheckIn: boolean;
    canCheckOut: boolean;
    stayUrl: string;
    folioUrl: string;
    statusUrl: string;
};

type Props = {
    operations: {
        tab: 'arrivals' | 'departures' | 'in_house';
        date: string;
        businessDate: string;
        currency: string;
        arrivalsCount: number;
        departuresCount: number;
        inHouseCount: number;
        rows: OperationRow[];
    };
    canManage: boolean;
    baseUrl: string;
};

export default function OperationsIndex({ operations, canManage, baseUrl }: Props) {
    const tabs: { key: 'arrivals' | 'departures' | 'in_house'; label: string; count: number }[] = [
        { key: 'arrivals', label: 'Arrivals', count: operations.arrivalsCount },
        { key: 'departures', label: 'Departures', count: operations.departuresCount },
        { key: 'in_house', label: 'In-house', count: operations.inHouseCount },
    ];

    return (
        <AppLayout
            title="Daily operations"
            actions={
                <Link href={`${baseUrl}/calendar`} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    Stay calendar
                </Link>
            }
        >
            <Head title="Daily operations" />

            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2" role="tablist" aria-label="Operations lists">
                    {tabs.map((t) => {
                        const active = operations.tab === t.key;
                        return (
                            <Link
                                key={t.key}
                                href={`${baseUrl}/operations?tab=${t.key}&date=${operations.date}`}
                                className={buttonVariants({
                                    size: 'sm',
                                    variant: active ? 'default' : 'outline',
                                })}
                            >
                                <span>{t.label}</span>
                                <Badge variant={active ? 'secondary' : 'outline'} className="tabular-nums">
                                    {t.count}
                                </Badge>
                            </Link>
                        );
                    })}
                </div>
                <span className="text-sm text-muted-foreground tabular-nums">Date: {operations.date}</span>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle className="capitalize">{operations.tab.replace('_', '-')}</CardTitle>
                    <CardDescription>
                        Active stays for {operations.date} (property business date {operations.businessDate}).
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {operations.rows.length === 0 ? (
                        <p className="py-8 text-center text-sm text-muted-foreground">
                            No stays in this list for {operations.date}.
                        </p>
                    ) : (
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Reference</TableHead>
                                        <TableHead>Guest</TableHead>
                                        <TableHead>Unit</TableHead>
                                        <TableHead>Dates</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Balance ({operations.currency})</TableHead>
                                        <TableHead className="text-right">Actions</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {operations.rows.map((row) => (
                                        <TableRow key={row.id}>
                                            <TableCell className="font-mono text-xs">
                                                <Link href={row.stayUrl} className="underline-offset-4 hover:underline">
                                                    {row.reference}
                                                </Link>
                                            </TableCell>
                                            <TableCell>
                                                <div className="flex flex-col">
                                                    <span className="font-medium">{row.guestName}</span>
                                                    {row.guestPhone && (
                                                        <span className="text-xs text-muted-foreground tabular-nums">
                                                            {row.guestPhone}
                                                        </span>
                                                    )}
                                                </div>
                                            </TableCell>
                                            <TableCell>
                                                <div className="flex flex-col">
                                                    <span>
                                                        {row.unitName} · {row.unitTypeName}
                                                    </span>
                                                    <span className="text-xs text-muted-foreground">
                                                        {row.unitCleaning}
                                                    </span>
                                                </div>
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                <div>
                                                    {row.arrivalDate} to {row.departureDate} ({row.nights}n)
                                                </div>
                                                {row.overdue && (
                                                    <span className="text-xs font-medium text-destructive">
                                                        Overdue
                                                    </span>
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                <StatusBadge badge={row.status} />
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {row.folioBalance}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex items-center justify-end gap-2">
                                                    {canManage && row.canCheckIn && (
                                                        <Form action={row.statusUrl} method="post">
                                                            {({ processing }) => (
                                                                <>
                                                                    <input
                                                                        type="hidden"
                                                                        name="status"
                                                                        value="checked_in"
                                                                    />
                                                                    <Button
                                                                        type="submit"
                                                                        size="sm"
                                                                        loading={processing}
                                                                    >
                                                                        Check in
                                                                    </Button>
                                                                </>
                                                            )}
                                                        </Form>
                                                    )}
                                                    {canManage && row.canCheckOut && (
                                                        <Form action={row.statusUrl} method="post">
                                                            {({ processing }) => (
                                                                <>
                                                                    <input
                                                                        type="hidden"
                                                                        name="status"
                                                                        value="checked_out"
                                                                    />
                                                                    <Button
                                                                        type="submit"
                                                                        size="sm"
                                                                        variant="outline"
                                                                        loading={processing}
                                                                    >
                                                                        Check out
                                                                    </Button>
                                                                </>
                                                            )}
                                                        </Form>
                                                    )}
                                                    <Link
                                                        href={row.folioUrl}
                                                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                                                    >
                                                        Folio
                                                    </Link>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
