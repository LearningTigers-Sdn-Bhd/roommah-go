import { Head } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type ChargeItemRow = {
    id: number;
    name: string;
    default_amount: string | null;
    charging_unit: string;
    active: boolean;
    transaction_code?: { code: string };
};

type TaxRow = {
    id: number;
    name: string;
    code: string;
    rate_type: string;
    rate: string;
    enabled: boolean;
};

type PaymentMethodRow = {
    id: number;
    name: string;
    type: string;
    requires_reference: boolean;
    active: boolean;
    transaction_code?: { code: string };
};

type Props = {
    chargeItems: ChargeItemRow[];
    taxes: TaxRow[];
    paymentMethods: PaymentMethodRow[];
};

export default function Catalogues({ chargeItems, taxes, paymentMethods }: Props) {
    return (
        <AppLayout title="Catalogues">
            <Head title="Catalogues" />
            <div className="grid gap-6">
                <Card>
                    <CardHeader>
                        <CardTitle>Charge items</CardTitle>
                        <CardDescription>
                            Extra fees and add-ons; each item owns a transaction code and is deactivated rather than
                            deleted.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Code</TableHead>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Charging</TableHead>
                                    <TableHead className="text-right">Default amount</TableHead>
                                    <TableHead>Status</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {chargeItems.map((item) => (
                                    <TableRow key={item.id}>
                                        <TableCell className="font-mono text-xs">
                                            {item.transaction_code?.code ?? '—'}
                                        </TableCell>
                                        <TableCell className="font-medium">{item.name}</TableCell>
                                        <TableCell>{item.charging_unit}</TableCell>
                                        <TableCell className="text-right tabular-nums">
                                            {item.default_amount ?? 'Enter when charging'}
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant={item.active ? 'success' : 'secondary'}>
                                                {item.active ? 'Active' : 'Inactive'}
                                            </Badge>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
                <div className="grid gap-6 lg:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle id="taxes">Taxes</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Code</TableHead>
                                        <TableHead>Name</TableHead>
                                        <TableHead className="text-right">Rate</TableHead>
                                        <TableHead>Status</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {taxes.map((tax) => (
                                        <TableRow key={tax.id}>
                                            <TableCell className="font-mono text-xs">{tax.code}</TableCell>
                                            <TableCell className="font-medium">{tax.name}</TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {tax.rate_type === 'percent' ? `${tax.rate}%` : tax.rate}
                                            </TableCell>
                                            <TableCell>
                                                <Badge variant={tax.enabled ? 'success' : 'secondary'}>
                                                    {tax.enabled ? 'Enabled' : 'Disabled'}
                                                </Badge>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle id="payment-methods">Payment methods</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Code</TableHead>
                                        <TableHead>Name</TableHead>
                                        <TableHead>Status</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {paymentMethods.map((pm) => (
                                        <TableRow key={pm.id}>
                                            <TableCell className="font-mono text-xs">
                                                {pm.transaction_code?.code ?? '—'}
                                            </TableCell>
                                            <TableCell className="font-medium">{pm.name}</TableCell>
                                            <TableCell>
                                                <Badge variant={pm.active ? 'success' : 'secondary'}>
                                                    {pm.active ? 'Active' : 'Inactive'}
                                                </Badge>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
