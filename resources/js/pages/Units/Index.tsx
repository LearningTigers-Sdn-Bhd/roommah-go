import { Head } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import type { BedRow } from '@/components/pms/units/dorm-beds-panel';
import { DormBedsDialog } from '@/components/pms/units/dorm-beds-panel';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface UnitRow {
    id: number;
    unit_type_id: number;
    name: string;
    status: string;
    housekeeping_status: string;
    archived_at: string | null;
}

interface UnitTypeOption {
    id: number;
    name: string;
    sell_unit?: string;
}

type Props = {
    units: UnitRow[];
    unitTypes?: UnitTypeOption[];
    beds?: BedRow[];
    bedPrefixes?: Record<number, string>;
    bedLimit?: number;
    bedsEnabled?: boolean;
    baseUrl?: string;
    canManage?: boolean;
};

export default function UnitsIndex({
    units,
    unitTypes = [],
    beds = [],
    bedPrefixes = {},
    bedLimit = 50,
    bedsEnabled = false,
    baseUrl = '',
    canManage = false,
}: Props) {
    const [selectedUnit, setSelectedUnit] = useState<UnitRow | null>(null);
    const bedTypeIds = useMemo(
        () => new Set(unitTypes.filter((t) => t.sell_unit === 'bed').map((t) => t.id)),
        [unitTypes],
    );
    const activeBedCount = useMemo(() => {
        const counts = new Map<number, number>();
        for (const bed of beds) {
            if (!bed.archived_at) {
                counts.set(bed.unit_id, (counts.get(bed.unit_id) ?? 0) + 1);
            }
        }
        return counts;
    }, [beds]);

    const showBedsColumn = bedsEnabled || bedTypeIds.size > 0;

    return (
        <AppLayout title="Units">
            <Head title="Units" />
            <Card>
                <CardHeader>
                    <CardTitle>Units</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Unit</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Housekeeping</TableHead>
                                {showBedsColumn && <TableHead>Beds</TableHead>}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {units.map((unit) => {
                                const isDorm = bedTypeIds.has(unit.unit_type_id);
                                return (
                                    <TableRow key={unit.id}>
                                        <TableCell className="font-medium">{unit.name}</TableCell>
                                        <TableCell>
                                            <Badge variant={unit.archived_at ? 'secondary' : 'success'}>
                                                {unit.archived_at ? 'Archived' : unit.status}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="capitalize">{unit.housekeeping_status}</TableCell>
                                        {showBedsColumn && (
                                            <TableCell>
                                                {isDorm ? (
                                                    <div className="flex items-center gap-2">
                                                        <span className="text-sm tabular-nums">
                                                            {activeBedCount.get(unit.id) ?? 0}
                                                        </span>
                                                        {bedsEnabled && (
                                                            <Button
                                                                type="button"
                                                                size="sm"
                                                                variant="outline"
                                                                onClick={() => setSelectedUnit(unit)}
                                                            >
                                                                Beds
                                                            </Button>
                                                        )}
                                                    </div>
                                                ) : (
                                                    <span className="text-xs text-muted-foreground">—</span>
                                                )}
                                            </TableCell>
                                        )}
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
            <DormBedsDialog
                unit={selectedUnit}
                beds={beds}
                defaultPrefix={selectedUnit ? (bedPrefixes[selectedUnit.id] ?? 'A') : 'A'}
                bedLimit={bedLimit}
                baseUrl={baseUrl}
                canManage={canManage}
                onClose={() => setSelectedUnit(null)}
            />
        </AppLayout>
    );
}
