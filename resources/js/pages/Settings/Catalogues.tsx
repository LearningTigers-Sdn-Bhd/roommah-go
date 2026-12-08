import { Head, Link } from '@inertiajs/react';

import { CatalogueCode } from '@/components/pms/catalogues/catalogue-code';
import { TaxLinks } from '@/components/pms/catalogues/tax-links';
import type { CatalogueHistory } from '@/components/pms/transaction-code-history';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type ChargeItemRow = {
    id: number;
    name: string;
    default_amount: string | null;
    charging_unit: string;
    active: boolean;
    transaction_code?: { id: number; code: string };
};

type TaxRow = {
    id: number;
    name: string;
    code: string;
    rate_type: string;
    rate: string;
    enabled: boolean;
    transaction_code?: { id: number; code: string };
};

type PaymentMethodRow = {
    id: number;
    name: string;
    type: string;
    requires_reference: boolean;
    active: boolean;
    transaction_code?: { id: number; code: string };
};

type Props = {
    chargeItems: ChargeItemRow[];
    taxes: TaxRow[];
    paymentMethods: PaymentMethodRow[];
    codeHistory: CatalogueHistory;
    codeTaxIds: Record<number, number[]>;
    unitRevenueTaxIds: number[];
    dayUseTaxIds: number[];
    urls: {
        discounts: string;
        bankAccounts: string;
        codes: string;
        chargeItems: string;
        agentPayments: string;
        unitTaxes: string;
        dayUseTaxes: string;
    };
};

export default function Catalogues(props: Props) {
    const { chargeItems, taxes, paymentMethods, codeHistory, codeTaxIds, unitRevenueTaxIds, dayUseTaxIds, urls } =
        props;
    function renderCode(catalogue: string, item: ChargeItemRow | TaxRow | PaymentMethodRow) {
        const code = item.transaction_code;
        return (
            <CatalogueCode
                code={code?.code ?? ('code' in item ? item.code : '')}
                name={item.name}
                url={`${urls.codes}/${catalogue}/${item.id}/code`}
                history={code ? (codeHistory[code.id] ?? []) : []}
            />
        );
    }

    return (
        <AppLayout title="Catalogues">
            <Head title="Catalogues" />
            <div className="grid gap-6">
                <div className="flex flex-wrap gap-2">
                    <Link href={urls.discounts} className={buttonVariants({ variant: 'outline' })}>
                        Discounts
                    </Link>
                    <Link href={urls.bankAccounts} className={buttonVariants({ variant: 'outline' })}>
                        Bank accounts
                    </Link>
                    <Link href={urls.agentPayments} className={buttonVariants({ variant: 'outline' })}>
                        Agent payments
                    </Link>
                </div>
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
                                    <TableHead>Taxes</TableHead>
                                    <TableHead>Add-ons</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {chargeItems.map((item) => (
                                    <TableRow key={item.id}>
                                        <TableCell>{renderCode('charge-items', item)}</TableCell>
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
                                        <TableCell>
                                            <TaxLinks
                                                url={`${urls.chargeItems}/${item.id}/taxes`}
                                                taxes={taxes}
                                                selected={
                                                    item.transaction_code
                                                        ? (codeTaxIds[item.transaction_code.id] ?? [])
                                                        : []
                                                }
                                                label={`Taxes on ${item.name}`}
                                            />
                                        </TableCell>
                                        <TableCell>
                                            <Link className="underline" href={`${urls.chargeItems}/${item.id}/add-ons`}>
                                                Configure
                                            </Link>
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
                            <CardDescription>
                                A tax applies only to the charges linked to it. Unit revenue covers nights, no-shows,
                                cancellations, late checkouts and early departures.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="grid gap-4">
                            <div className="grid gap-1 text-sm">
                                <span className="font-medium">Unit revenue taxes</span>
                                <TaxLinks
                                    url={urls.unitTaxes}
                                    taxes={taxes}
                                    selected={unitRevenueTaxIds}
                                    label="Unit revenue taxes"
                                />
                                <span className="font-medium">Day-use taxes</span>
                                <TaxLinks
                                    url={urls.dayUseTaxes}
                                    taxes={taxes}
                                    selected={dayUseTaxIds ?? []}
                                    label="Day-use taxes"
                                />
                            </div>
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
                                            <TableCell>{renderCode('taxes', tax)}</TableCell>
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
                                            <TableCell>{renderCode('payment-methods', pm)}</TableCell>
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
