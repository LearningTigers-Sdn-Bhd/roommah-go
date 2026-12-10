import { DayUseConversion, type DayUseConversionProps } from '@/components/pms/stays/day-use-conversion';
import { DayUseActions, type DayUseAction } from '@/components/pms/stays/day-use-actions';
import { ChangePackageParty } from '@/components/pms/stays/change-package-party';
import { AgentBillCard, type AgentBill } from '@/components/pms/stays/agent-bill';
import { Form, Head, Link } from '@inertiajs/react';

import {
    StayDoorPasscodesCard,
    type StayDoorPasscodesProps,
} from '@/components/pms/door-locks/stay-door-passcodes-card';
import { StayClassification } from '@/components/pms/stays/stay-classification';
import { UpdateBookingCompany, type BookingCompanyOption } from '@/components/pms/stays/booking-company';
import { ReservationPaymentSchedule, type PaymentSchedule } from '@/components/pms/stays/reservation-payment-schedule';
import { StayAddOns } from '@/components/pms/stays/stay-add-ons';
import {
    StayPackageActivitiesCard,
    StayPackageCard,
    type StayPackageActivityRow,
    type StayPackageCardProps,
} from '@/components/pms/stays/stay-package-card';
import type { ComponentProps } from 'react';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface StaySummaryProps {
    summary: {
        sales_person: { id: number; name: string } | null;
        stay: {
            id: number;
            reference: string;
            short_code: string | null;
            arrival_date: string;
            departure_date: string;
            status: string;
            overbooked?: boolean;
            test_booking?: boolean;
            market_segment?: { id: number; name: string };
        };
        remarks: { kind: string; body: string }[];
        nights: { id: number; date: string; amount: string }[];
        total_stay_amount: string;
        folio_balance: string;
        bank_accounts: {
            id: number;
            bank_name: string;
            account_name: string;
            account_number: string;
            swift_code: string | null;
        }[];
        payment_notes: string | null;
    };
    dayUseLabel?: string;
    dayUseActions?: DayUseAction[];
    dayUseConversion?: DayUseConversionProps | null;
    canManage?: boolean;
    canOverrideCredit?: boolean;
    canViewRegistrationCard?: boolean;
    doorPasscodes?: StayDoorPasscodesProps;
    folioUrl: string;
    transportUrl?: string;
    facilitiesUrl?: string;
    returningGuestUrl?: string;
    groupUrl?: string;
    companies?: BookingCompanyOption[];
    companyId?: number | null;
    companyUrl?: string;
    agentBill?: AgentBill | null;
    paymentSchedule?: PaymentSchedule;
    addOns: ComponentProps<typeof StayAddOns>['rows'];
    addOnOptions?: ComponentProps<typeof StayAddOns>['options'];
    addOnUrl?: string;
    registrationCardUrl: string;
    conciergeLinkUrl?: string;
    marketSegments?: { id: number; name: string }[];
    marketSegmentUrl?: string;
    salesPeople?: { id: number; name: string }[];
    salesPersonUrl?: string;
    packageParty?: ComponentProps<typeof ChangePackageParty>;
    packageCard?: StayPackageCardProps | null;
    packageActivities?: StayPackageActivityRow[];
}

export default function StayShow({
    summary,
    dayUseLabel,
    dayUseActions,
    dayUseConversion,
    canManage,
    canOverrideCredit,
    canViewRegistrationCard,
    doorPasscodes,
    folioUrl,
    transportUrl,
    facilitiesUrl,
    returningGuestUrl,
    groupUrl,
    companies = [],
    companyId,
    companyUrl,
    agentBill,
    paymentSchedule,
    addOns,
    addOnOptions = [],
    addOnUrl,
    registrationCardUrl,
    conciergeLinkUrl,
    marketSegments = [],
    marketSegmentUrl,
    salesPeople = [],
    salesPersonUrl,
    packageCard,
    packageParty,
    packageActivities = [],
}: StaySummaryProps) {
    const { stay } = summary;
    return (
        <AppLayout title={stay.reference}>
            <Head title={stay.reference} />
            <div className="flex flex-col gap-6">
                {returningGuestUrl && (
                    <p role="status" className="rounded-lg border bg-muted/40 px-4 py-2 text-sm">
                        This guest may have stayed here before.{' '}
                        <Link href={returningGuestUrl} className="font-medium underline">
                            Compare and merge profiles
                        </Link>
                    </p>
                )}
                <Card>
                    <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                        <div>
                            <CardTitle>
                                {stay.reference} {stay.short_code ? `· ${stay.short_code}` : ''}
                            </CardTitle>
                            <CardDescription className="tabular-nums">
                                {stay.arrival_date} {dayUseLabel ? `· ${dayUseLabel}` : `– ${stay.departure_date}`} ·{' '}
                                {stay.status}
                                {stay.overbooked ? ' · Overbooked (unassigned)' : ''}
                                {stay.test_booking ? ' · Test booking' : ''}
                            </CardDescription>
                        </div>
                        <div className="flex flex-wrap gap-2">
                            {groupUrl && (
                                <Link href={groupUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                    View group
                                </Link>
                            )}
                            {transportUrl && (
                                <Link
                                    href={transportUrl}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Transport
                                </Link>
                            )}
                            <Link href={folioUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                Open folio
                            </Link>
                            {facilitiesUrl && (
                                <Link
                                    href={facilitiesUrl}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Activities &amp; facilities
                                </Link>
                            )}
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
                    <CardContent className="flex flex-wrap items-center gap-6 text-sm tabular-nums">
                        {canManage && dayUseLabel && dayUseActions && (
                            <DayUseActions actions={dayUseActions} hours={dayUseLabel} />
                        )}
                        {packageParty && <ChangePackageParty {...packageParty} />}
                        {dayUseConversion && <DayUseConversion {...dayUseConversion} />}
                        <span>Stay total: {summary.total_stay_amount}</span>
                        <span>Folio balance: {summary.folio_balance}</span>
                        {(stay.market_segment || marketSegments.length > 0) && (
                            <StayClassification
                                label="Market segment"
                                field="market_segment_id"
                                options={marketSegments}
                                selected={stay.market_segment}
                                url={marketSegmentUrl}
                            />
                        )}
                        <StayClassification
                            label="Sales person"
                            field="sales_person_id"
                            options={salesPeople}
                            selected={summary.sales_person}
                            url={salesPersonUrl}
                        />
                    </CardContent>
                </Card>
                {doorPasscodes && <StayDoorPasscodesCard {...doorPasscodes} />}
                {packageCard && <StayPackageCard card={packageCard} />}
                <StayPackageActivitiesCard activities={packageActivities} />
                {companyUrl && (
                    <UpdateBookingCompany
                        companyId={companyId}
                        companies={companies}
                        url={companyUrl}
                        canOverrideCredit={canOverrideCredit}
                    />
                )}
                <ReservationPaymentSchedule schedule={paymentSchedule} />
                <AgentBillCard bill={agentBill} />
                <StayAddOns
                    rows={addOns}
                    options={
                        dayUseLabel
                            ? addOnOptions.filter((item) => !item.charging_unit.endsWith('_night'))
                            : addOnOptions
                    }
                    url={['confirmed', 'checked_in'].includes(stay.status) ? addOnUrl : undefined}
                />
                {(summary.bank_accounts.length > 0 || summary.payment_notes) && (
                    <Card>
                        <CardHeader>
                            <CardTitle>Payment details</CardTitle>
                        </CardHeader>
                        <CardContent className="grid gap-3 text-sm">
                            {summary.bank_accounts.map((account) => (
                                <div key={account.id} className="grid gap-1">
                                    <p className="font-medium">
                                        {account.bank_name} · {account.account_name}
                                    </p>
                                    <p className="tabular-nums">
                                        {account.account_number}
                                        {account.swift_code && ` · ${account.swift_code}`}
                                    </p>
                                </div>
                            ))}
                            {summary.payment_notes && <p className="whitespace-pre-wrap">{summary.payment_notes}</p>}
                        </CardContent>
                    </Card>
                )}
                {!dayUseLabel && (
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
                )}
            </div>
        </AppLayout>
    );
}
