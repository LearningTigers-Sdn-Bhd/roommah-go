import { Head, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface SourceRow {
    id: number;
    name: string;
    type: string;
    is_system: boolean;
    is_active: boolean;
}

export default function BookingSources({
    sources,
    marketSegmentsUrl,
}: {
    sources: SourceRow[];
    marketSegmentsUrl: string;
}) {
    return (
        <AppLayout
            title="Booking sources"
            actions={
                <Link href={marketSegmentsUrl} className={buttonVariants({ variant: 'outline' })}>
                    Market segments
                </Link>
            }
        >
            <Head title="Booking sources" />
            <Card>
                <CardHeader>
                    <CardTitle>Booking sources</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Name</TableHead>
                                <TableHead>Type</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {sources.map((src) => (
                                <TableRow key={src.id}>
                                    <TableCell className="font-medium">{src.name}</TableCell>
                                    <TableCell className="capitalize">{src.type.replaceAll('_', ' ')}</TableCell>
                                    <TableCell>
                                        <Badge variant={src.is_active ? 'success' : 'secondary'}>
                                            {src.is_active ? 'Active' : 'Inactive'}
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
