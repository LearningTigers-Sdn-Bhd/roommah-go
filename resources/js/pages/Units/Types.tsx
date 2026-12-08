import { Head } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface UnitTypeRow {
    id: number;
    name: string;
    sell_unit?: string;
    max_adults: number;
    max_children: number;
    base_occupancy: number;
    archived_at: string | null;
}

export default function UnitTypes({ unitTypes, bedsEnabled }: { unitTypes: UnitTypeRow[]; bedsEnabled?: boolean }) {
    const showSellUnit = Boolean(bedsEnabled || unitTypes.some((u) => u.sell_unit === 'bed'));
    return (
        <AppLayout title="Unit types">
            <Head title="Unit types" />
            <Card>
                <CardHeader>
                    <CardTitle>Unit types</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Name</TableHead>
                                {showSellUnit && <TableHead>Sold as</TableHead>}
                                <TableHead>Included guests</TableHead>
                                <TableHead>Capacity</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {unitTypes.map((item) => (
                                <TableRow key={item.id}>
                                    <TableCell className="font-medium">{item.name}</TableCell>
                                    {showSellUnit && (
                                        <TableCell>
                                            <Badge variant="outline">
                                                {item.sell_unit === 'bed' ? 'Per bed' : 'Whole unit'}
                                            </Badge>
                                        </TableCell>
                                    )}
                                    <TableCell className="tabular-nums">{item.base_occupancy}</TableCell>
                                    <TableCell className="tabular-nums">
                                        {item.max_adults} adults · {item.max_children} children
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant={item.archived_at ? 'secondary' : 'success'}>
                                            {item.archived_at ? 'Archived' : 'Active'}
                                        </Badge>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
