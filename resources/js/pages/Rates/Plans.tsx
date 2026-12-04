import { Head } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface RatePlanRow {
    id: number;
    name: string;
    pricing_basis: string;
    nightly_rate: string;
    active: boolean;
    archived_at: string | null;
}

export default function RatePlans({ plans }: { plans: RatePlanRow[] }) {
    return (
        <AppLayout title="Rate plans">
            <Head title="Rate plans" />
            <Card>
                <CardHeader>
                    <CardTitle>Rate plans</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Plan</TableHead>
                                <TableHead>Pricing</TableHead>
                                <TableHead>Default rate</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {plans.map((plan) => (
                                <TableRow key={plan.id}>
                                    <TableCell className="font-medium">{plan.name}</TableCell>
                                    <TableCell className="capitalize">
                                        {plan.pricing_basis.replaceAll('_', ' ')}
                                    </TableCell>
                                    <TableCell className="tabular-nums">{plan.nightly_rate}</TableCell>
                                    <TableCell>
                                        <Badge variant={plan.archived_at || !plan.active ? 'secondary' : 'success'}>
                                            {plan.archived_at || !plan.active ? 'Archived' : 'Active'}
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
