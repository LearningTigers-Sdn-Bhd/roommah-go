import { Head } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface UnitBlockRow {
    id: number;
    unit_id: number;
    reason: string;
    starts_on: string;
    ends_on: string;
    notes: string | null;
    completed_at: string | null;
}

export default function UnitBlocks({ blocks }: { blocks: UnitBlockRow[] }) {
    return (
        <AppLayout title="Unit blocks">
            <Head title="Unit blocks" />
            <Card>
                <CardHeader>
                    <CardTitle>Unit blocks</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Unit ID</TableHead>
                                <TableHead>Reason</TableHead>
                                <TableHead>Nights</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {blocks.map((block) => (
                                <TableRow key={block.id}>
                                    <TableCell className="tabular-nums">{block.unit_id}</TableCell>
                                    <TableCell className="capitalize">{block.reason.replaceAll('_', ' ')}</TableCell>
                                    <TableCell className="tabular-nums">
                                        {block.starts_on} – {block.ends_on}
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant={block.completed_at ? 'secondary' : 'warning'}>
                                            {block.completed_at ? 'Ended' : 'Active'}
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
