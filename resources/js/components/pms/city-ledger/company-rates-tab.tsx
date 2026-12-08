import { Link } from '@inertiajs/react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type CompanyRate = {
    id: number;
    name: string;
    pricing: string;
    atDesk: boolean;
    inPortal: boolean;
    url: string;
};

export function CompanyRatesTab({ market, rates }: { market: string | null; rates: CompanyRate[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Company rates</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-3">
                <p className="text-sm text-muted-foreground">Market: {market ?? 'Not set'}</p>
                {rates.length ? (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Rate plan</TableHead>
                                <TableHead>Pricing</TableHead>
                                <TableHead>Front desk</TableHead>
                                <TableHead>Portal</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {rates.map((rate) => (
                                <TableRow key={rate.id}>
                                    <TableCell>
                                        {rate.url ? (
                                            <Link className="underline underline-offset-4" href={rate.url}>
                                                {rate.name}
                                            </Link>
                                        ) : (
                                            rate.name
                                        )}
                                    </TableCell>
                                    <TableCell>{rate.pricing}</TableCell>
                                    <TableCell>{rate.atDesk ? 'Yes' : '—'}</TableCell>
                                    <TableCell>{rate.inPortal ? 'Yes' : '—'}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                ) : (
                    <p className="text-sm text-muted-foreground">
                        No company rates yet. Set them in the rate plan’s company access settings.
                    </p>
                )}
            </CardContent>
        </Card>
    );
}
