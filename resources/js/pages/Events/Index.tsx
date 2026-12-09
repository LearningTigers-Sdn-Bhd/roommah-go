import { Form, Head, Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData, EnumOption } from '@/types/pms';

type EventRow = {
    id: number;
    number: string;
    name: string;
    payer: string;
    starts_on: string;
    ends_on: string;
    status: string;
    balance: string;
    status_badge: BadgeData;
};

type Props = {
    events: EventRow[];
    filters: { search: string; status: string; month: string };
    statusOptions: EnumOption[];
    currency: string;
    canManage: boolean;
    baseUrl: string;
};

const monthOptions = [
    { value: 'this_month', label: 'This month' },
    { value: 'next_month', label: 'Next month' },
    { value: 'last_month', label: 'Last month' },
    { value: 'all', label: 'All dates' },
];

export default function EventsIndex({ events, filters, statusOptions, currency, canManage, baseUrl }: Props) {
    const statuses = [{ value: '', label: 'All statuses' }, ...statusOptions];

    return (
        <AppLayout
            title="Non-room reservations"
            actions={
                canManage ? (
                    <Link href={`${baseUrl}/new`} className={buttonVariants({ size: 'sm' })}>
                        <Plus className="size-4" aria-hidden="true" />
                        New event
                    </Link>
                ) : undefined
            }
        >
            <Head title="Non-room reservations" />
            <Form method="get" action={baseUrl} className="flex flex-wrap items-end gap-3">
                {({ processing }) => (
                    <>
                        <Input
                            name="search"
                            defaultValue={filters.search}
                            placeholder="Search number, name or payer"
                            aria-label="Search events"
                            className="w-60"
                        />
                        <Select name="status" items={statuses} defaultValue={filters.status}>
                            <SelectTrigger className="w-40" aria-label="Status filter">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectPopup>
                                {statuses.map((o) => (
                                    <SelectItem key={o.value} value={o.value}>
                                        {o.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                        <Select name="month" items={monthOptions} defaultValue={filters.month}>
                            <SelectTrigger className="w-40" aria-label="Month filter">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectPopup>
                                {monthOptions.map((o) => (
                                    <SelectItem key={o.value} value={o.value}>
                                        {o.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                        <Button type="submit" size="sm" variant="outline" loading={processing}>
                            Apply
                        </Button>
                    </>
                )}
            </Form>
            <Card>
                <CardContent className="pt-6">
                    {events.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No events match these filters.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>No.</TableHead>
                                    <TableHead>Event</TableHead>
                                    <TableHead>Payer</TableHead>
                                    <TableHead>Dates</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Balance ({currency})</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {events.map((e) => (
                                    <TableRow key={e.id}>
                                        <TableCell className="font-mono text-xs tabular-nums">
                                            <Link href={`${baseUrl}/${e.id}`} className="hover:underline">
                                                {e.number}
                                            </Link>
                                        </TableCell>
                                        <TableCell className="font-medium">
                                            <Link href={`${baseUrl}/${e.id}`} className="hover:underline">
                                                {e.name}
                                            </Link>
                                        </TableCell>
                                        <TableCell>{e.payer}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {e.starts_on === e.ends_on ? e.starts_on : `${e.starts_on} – ${e.ends_on}`}
                                        </TableCell>
                                        <TableCell>
                                            <StatusBadge badge={e.status_badge} />
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{e.balance}</TableCell>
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
