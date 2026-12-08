import { Form } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { BadgeData, EnumOption } from '@/types/pms';

export type CleaningBedRowData = {
    id: number;
    label: string;
    status: BadgeData;
    moves: EnumOption[];
    isBlocked: boolean;
    stayState: string;
    guestName: string | null;
    guestRemark: string | null;
    statusUrl: string;
};

export type CleaningDormUnitData = {
    unitId: number;
    unitName: string;
    unitTypeName: string;
    housekeepingStatus: BadgeData;
    isBlocked: boolean;
    dorm: {
        occupancy: string;
        movements: string[];
        dirtyCount: number;
        activeBedCount: number;
        bookingNoteCount: number;
        summaryLabel: string;
    };
    beds: CleaningBedRowData[];
};

export function DormBedsCard({ dormUnits }: { dormUnits: CleaningDormUnitData[] }) {
    if (dormUnits.length === 0) return null;

    return (
        <Card>
            <CardHeader>
                <CardTitle>Dorm beds</CardTitle>
                <CardDescription>
                    Each bed tracks its own cleaning status; the dorm summary updates automatically.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
                {dormUnits.map((unit) => (
                    <div key={unit.unitId} className="flex flex-col gap-3 rounded-lg border p-4">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex flex-wrap items-center gap-2">
                                <span className="font-medium">{unit.unitName}</span>
                                <span className="text-xs text-muted-foreground">{unit.unitTypeName}</span>
                                {unit.isBlocked ? (
                                    <Badge variant="destructive">Blocked</Badge>
                                ) : (
                                    <StatusBadge badge={unit.housekeepingStatus} />
                                )}
                                <Badge variant="outline" className="tabular-nums">
                                    {unit.dorm.summaryLabel}
                                </Badge>
                            </div>
                            <div className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground tabular-nums">
                                <span>{unit.dorm.occupancy}</span>
                                {unit.dorm.movements.map((m) => (
                                    <Badge key={m} variant="secondary">
                                        {m}
                                    </Badge>
                                ))}
                            </div>
                        </div>

                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Bed</TableHead>
                                        <TableHead>Stay</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Actions</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {unit.beds.map((bed) => (
                                        <TableRow key={bed.id}>
                                            <TableCell className="font-medium">{bed.label}</TableCell>
                                            <TableCell>
                                                <div className="flex flex-col gap-0.5 text-sm">
                                                    <span>
                                                        {bed.stayState}
                                                        {bed.guestName ? ` · ${bed.guestName}` : ''}
                                                    </span>
                                                    {bed.guestRemark && (
                                                        <span className="text-xs text-muted-foreground">
                                                            {bed.guestRemark}
                                                        </span>
                                                    )}
                                                </div>
                                            </TableCell>
                                            <TableCell>
                                                {bed.isBlocked ? (
                                                    <Badge variant="destructive">Blocked</Badge>
                                                ) : (
                                                    <StatusBadge badge={bed.status} />
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex flex-wrap items-center justify-end gap-1.5">
                                                    {bed.moves.map((move) => (
                                                        <Form key={move.value} action={bed.statusUrl} method="put">
                                                            {({ processing }) => (
                                                                <>
                                                                    <input
                                                                        type="hidden"
                                                                        name="status"
                                                                        value={move.value}
                                                                    />
                                                                    <Button
                                                                        type="submit"
                                                                        size="sm"
                                                                        variant={
                                                                            move.value === 'dirty'
                                                                                ? 'outline'
                                                                                : 'default'
                                                                        }
                                                                        loading={processing}
                                                                    >
                                                                        Mark {move.label.toLowerCase()}
                                                                    </Button>
                                                                </>
                                                            )}
                                                        </Form>
                                                    ))}
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
