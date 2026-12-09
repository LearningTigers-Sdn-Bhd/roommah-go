import { router } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { FacilityBookingRow } from './types';

type Props = {
    rows: FacilityBookingRow[];
    currency: string;
    baseUrl: string;
    showChargeTo?: boolean;
    canBook: boolean;
    canPost: boolean;
    emptyText: string;
    onEdit: (row: FacilityBookingRow) => void;
};

export function FacilityBookingsTable({
    rows,
    currency,
    baseUrl,
    showChargeTo = false,
    canBook,
    canPost,
    emptyText,
    onEdit,
}: Props) {
    if (rows.length === 0) {
        return <p className="text-sm text-muted-foreground">{emptyText}</p>;
    }

    const total = rows
        .filter((r) => r.status !== 'cancelled' && r.amount != null)
        .reduce((sum, r) => sum + Number(r.amount), 0);

    return (
        <div className="overflow-x-auto">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Activity / facility</TableHead>
                        <TableHead>Date</TableHead>
                        <TableHead>Time</TableHead>
                        <TableHead>Qty</TableHead>
                        {showChargeTo && <TableHead>Charge to</TableHead>}
                        <TableHead className="text-right">Amount ({currency})</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rows.map((r) => {
                        const cancelled = r.status === 'cancelled';
                        const unit =
                            r.booked_by === 'person'
                                ? r.quantity === 1
                                    ? 'person'
                                    : 'people'
                                : r.quantity === 1
                                  ? 'item'
                                  : 'items';
                        return (
                            <TableRow key={r.id} className={cancelled ? 'opacity-60' : undefined}>
                                <TableCell>
                                    <div className="flex flex-col gap-0.5">
                                        <span className="font-medium">
                                            {r.facility}
                                            {r.private && (
                                                <Badge variant="outline" className="ml-2">
                                                    Private
                                                </Badge>
                                            )}
                                        </span>
                                        {r.notes && <span className="text-xs text-muted-foreground">{r.notes}</span>}
                                    </div>
                                </TableCell>
                                <TableCell className="tabular-nums">{r.booking_date}</TableCell>
                                <TableCell className="tabular-nums">
                                    {r.starts_at}–{r.ends_at}
                                </TableCell>
                                <TableCell className="tabular-nums">
                                    {r.quantity} {unit}
                                    {r.booked_by === 'person' && r.children > 0 && ` (${r.children} ch.)`}
                                </TableCell>
                                {showChargeTo && <TableCell>{r.folio_label}</TableCell>}
                                <TableCell className="text-right tabular-nums">
                                    <div>{r.amount ?? 'By hand'}</div>
                                    {r.posted && <span className="text-xs text-muted-foreground">Posted</span>}
                                </TableCell>
                                <TableCell>
                                    <StatusBadge badge={r.status_badge} />
                                </TableCell>
                                <TableCell className="text-right">
                                    {!cancelled && canBook && (
                                        <div className="inline-flex flex-wrap justify-end gap-1">
                                            <Button type="button" size="sm" variant="ghost" onClick={() => onEdit(r)}>
                                                Edit
                                            </Button>
                                            {canPost &&
                                                !r.posted &&
                                                r.status === 'confirmed' &&
                                                r.unit_amount != null && (
                                                    <Button
                                                        type="button"
                                                        size="sm"
                                                        variant="outline"
                                                        onClick={() =>
                                                            router.post(
                                                                `${baseUrl}/facility-bookings/${r.id}/posting`,
                                                                {},
                                                                { preserveScroll: true },
                                                            )
                                                        }
                                                    >
                                                        Post now
                                                    </Button>
                                                )}
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="ghost"
                                                onClick={() =>
                                                    router.post(
                                                        `${baseUrl}/facility-bookings/${r.id}/cancellation`,
                                                        {},
                                                        { preserveScroll: true },
                                                    )
                                                }
                                            >
                                                Cancel
                                            </Button>
                                        </div>
                                    )}
                                </TableCell>
                            </TableRow>
                        );
                    })}
                </TableBody>
            </Table>
            <div className="mt-3 flex justify-end text-sm font-medium tabular-nums">
                Total: {currency} {total.toFixed(2)}
            </div>
        </div>
    );
}
