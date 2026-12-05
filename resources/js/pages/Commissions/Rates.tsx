import { Form, Link } from '@inertiajs/react';

import {
    CommissionField,
    FinanceFormErrors,
    FinanceSelect,
    serviceName,
    ServiceOptions,
} from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Rate = { id: number; service: string; effective_from: string; rate: string };

export default function Rates({ rates, action }: { rates: Rate[]; action: string }) {
    return (
        <AppLayout title="Commission rates">
            <Link className="text-sm underline" href="/admin/commissions">
                Commissions
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>Schedule a rate</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form action={action} method="post" resetOnSuccess className="grid gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-wrap items-end gap-3">
                                    <FinanceSelect label="Service" name="service">
                                        <ServiceOptions />
                                    </FinanceSelect>
                                    <CommissionField
                                        label="Rate (%)"
                                        name="rate"
                                        type="number"
                                        min="0"
                                        max="100"
                                        step="0.01"
                                        required
                                    />
                                    <CommissionField
                                        label="Effective from"
                                        name="effective_from"
                                        type="date"
                                        required
                                    />
                                    <Button disabled={processing} type="submit">
                                        Schedule rate
                                    </Button>
                                </div>
                                <FinanceFormErrors errors={errors} />
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Service</TableHead>
                        <TableHead>Effective from</TableHead>
                        <TableHead>Rate</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rates.map((rate) => (
                        <TableRow key={rate.id}>
                            <TableCell>{serviceName(rate.service)}</TableCell>
                            <TableCell>{rate.effective_from}</TableCell>
                            <TableCell>{rate.rate}%</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
