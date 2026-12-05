import { Form, Head, Link } from '@inertiajs/react';

import {
    StayDoorPasscodesCard,
    type StayDoorPasscodesProps,
} from '@/components/pms/door-locks/stay-door-passcodes-card';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface StaySummaryProps {
    summary: {
        stay: {
            id: number;
            reference: string;
            short_code: string | null;
            arrival_date: string;
            departure_date: string;
            status: string;
            overbooked?: boolean;
            test_booking?: boolean;
        };
        remarks: { kind: string; body: string }[];
        nights: { id: number; date: string; amount: string }[];
        total_stay_amount: string;
        folio_balance: string;
    };
    canManage?: boolean;
    canViewRegistrationCard?: boolean;
    doorPasscodes?: StayDoorPasscodesProps;
    folioUrl: string;
    registrationCardUrl: string;
    conciergeLinkUrl?: string;
}

export default function StayShow({
    summary,
    canManage,
    canViewRegistrationCard,
    doorPasscodes,
    folioUrl,
    registrationCardUrl,
    conciergeLinkUrl,
}: StaySummaryProps) {
    const { stay } = summary;
    return (
        <AppLayout title={stay.reference}>
            <Head title={stay.reference} />
            <div className="flex flex-col gap-6">
                <Card>
                    <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                        <div>
                            <CardTitle>
                                {stay.reference} {stay.short_code ? `· ${stay.short_code}` : ''}
                            </CardTitle>
                            <CardDescription className="tabular-nums">
                                {stay.arrival_date} – {stay.departure_date} · {stay.status}
                                {stay.overbooked ? ' · Overbooked (unassigned)' : ''}
                                {stay.test_booking ? ' · Test booking' : ''}
                            </CardDescription>
                        </div>
                        <div className="flex flex-wrap gap-2">
                            <Link href={folioUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                Open folio
                            </Link>
                            {canViewRegistrationCard && (
                                <Link
                                    href={registrationCardUrl}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Registration card
                                </Link>
                            )}
                            {canManage && conciergeLinkUrl && (
                                <Form action={conciergeLinkUrl} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="send_email" value="true" />
                                            <Button type="submit" size="sm" variant="outline" loading={processing}>
                                                Email guest stay link
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    </CardHeader>
                    <CardContent className="flex gap-6 text-sm tabular-nums">
                        <span>Stay total: {summary.total_stay_amount}</span>
                        <span>Folio balance: {summary.folio_balance}</span>
                    </CardContent>
                </Card>
                {doorPasscodes && <StayDoorPasscodesCard {...doorPasscodes} />}
                <Card>
                    <CardHeader>
                        <CardTitle>Nights</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Date</TableHead>
                                    <TableHead className="text-right">Amount</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {summary.nights.map((n) => (
                                    <TableRow key={n.id}>
                                        <TableCell className="tabular-nums">{n.date}</TableCell>
                                        <TableCell className="text-right tabular-nums">{n.amount}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
