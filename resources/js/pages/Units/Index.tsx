import { Head } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface UnitRow {
    id: number;
    name: string;
    status: string;
    housekeeping_status: string;
    archived_at: string | null;
}

export default function UnitsIndex({ units }: { units: UnitRow[] }) {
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
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {units.map((unit) => (
                                <TableRow key={unit.id}>
                                    <TableCell className="font-medium">{unit.name}</TableCell>
                                    <TableCell>
                                        <Badge variant={unit.archived_at ? 'secondary' : 'success'}>
                                            {unit.archived_at ? 'Archived' : unit.status}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="capitalize">{unit.housekeeping_status}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
