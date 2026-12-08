import { AgentBillCard, type AgentBill } from '@/components/pms/stays/agent-bill';
import { Head, Link, useForm } from '@inertiajs/react';
import { UpdateBookingCompany } from '@/components/pms/stays/booking-company';
import { ReservationPaymentSchedule, type PaymentSchedule } from '@/components/pms/stays/reservation-payment-schedule';

import {
    groupSelectClass,
    GroupUnitFields,
    groupUnitBody,
    newGroupUnit,
    type GroupBookingOptions,
} from '@/components/pms/stays/group-unit-fields';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = GroupBookingOptions & {
    group: { id: number; name: string | null; reference: string; billing_mode: string; company_id: number | null };
    agentBill?: AgentBill | null;
    paymentSchedule: PaymentSchedule;
    pendingPaymentProofs: number;
    bookerName: string;
    stays: {
        id: number;
        reference: string;
        arrival_date: string;
        departure_date: string;
        status: string;
        unit?: { name: string };
        unit_type?: { name: string };
    }[];
    groupUrl: string;
    canManage: boolean;
    canOverrideCredit: boolean;
    allowAdd: boolean;
};

export default function Show(props: Props) {
    const { group, bookerName, stays, staysUrl } = props;
    const title = group.name || bookerName;

    return (
        <AppLayout
            title={title}
            actions={
                <>
                    <Link href={`${props.groupUrl}/folios`} className={buttonVariants({ variant: 'outline' })}>
                        Folios
                    </Link>
                    {props.canManage && (
                        <Link href={`${props.groupUrl}/check-out`} className={buttonVariants({ variant: 'outline' })}>
                            Check out all
                        </Link>
                    )}
                    <Link href={staysUrl} className={buttonVariants({ variant: 'outline' })}>
                        Back to stays
                    </Link>
                </>
            }
        >
            <Head title={title} />
            <Card>
                <CardHeader>
                    <CardTitle>{title}</CardTitle>
                    <p className="text-sm text-muted-foreground">
                        {group.reference} · {stays.length} {stays.length === 1 ? 'unit' : 'units'} · {bookerName}
                    </p>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Stay</TableHead>
                                <TableHead>Unit</TableHead>
                                <TableHead>Arrival</TableHead>
                                <TableHead>Departure</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {stays.map((stay) => (
                                <TableRow key={stay.id}>
                                    <TableCell>
                                        <Link className="underline" href={`${staysUrl}/${stay.id}`}>
                                            {stay.reference}
                                        </Link>
                                    </TableCell>
                                    <TableCell>{stay.unit?.name ?? stay.unit_type?.name ?? 'Unassigned'}</TableCell>
                                    <TableCell>{stay.arrival_date}</TableCell>
                                    <TableCell>{stay.departure_date}</TableCell>
                                    <TableCell className="capitalize">{stay.status.replaceAll('_', ' ')}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
            {props.canManage ? (
                <GroupSettings props={props} />
            ) : (
                <p className="text-sm">
                    Billing · {props.billingModes.find((mode) => mode.value === group.billing_mode)?.label}
                </p>
            )}
            {props.canManage && props.allowAdd && <AddUnit props={props} />}
            {props.canManage && (
                <UpdateBookingCompany
                    companyId={group.company_id}
                    canOverrideCredit={props.canOverrideCredit}
                    companies={props.companies}
                    url={`${props.groupUrl}/company`}
                />
            )}
            {props.pendingPaymentProofs > 0 && (
                <p className="text-sm">
                    <Link href={props.groupUrl + '/folios'} className="text-primary hover:underline">
                        Review payment proofs ({props.pendingPaymentProofs})
                    </Link>
                </p>
            )}
            <ReservationPaymentSchedule schedule={props.paymentSchedule} />
            <AgentBillCard bill={props.agentBill} />
        </AppLayout>
    );
}

function GroupSettings({ props }: { props: Props }) {
    const form = useForm({ name: props.group.name ?? '', billing_mode: props.group.billing_mode });
    return (
        <Card>
            <CardHeader>
                <CardTitle>Group details</CardTitle>
            </CardHeader>
            <CardContent>
                <form
                    className="grid max-w-xl gap-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(props.groupUrl, { preserveScroll: true });
                    }}
                >
                    <label className="grid gap-1.5 text-sm">
                        Group name
                        <Input
                            maxLength={200}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1.5 text-sm">
                        Billing
                        <select
                            className={groupSelectClass}
                            value={form.data.billing_mode}
                            onChange={(e) => form.setData('billing_mode', e.target.value)}
                        >
                            {props.billingModes.map((mode) => (
                                <option key={mode.value} value={mode.value}>
                                    {mode.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    {Object.values(form.errors).map((error) => (
                        <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                            {error}
                        </p>
                    ))}
                    <Button className="w-fit" loading={form.processing}>
                        Save group details
                    </Button>
                </form>
            </CardContent>
        </Card>
    );
}

function AddUnit({ props }: { props: Props }) {
    const form = useForm(newGroupUnit(props.today));
    return (
        <Card>
            <CardHeader>
                <CardTitle>Add a unit</CardTitle>
            </CardHeader>
            <CardContent>
                <form
                    className="grid max-w-xl gap-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform(groupUnitBody);
                        form.post(`${props.groupUrl}/stays`, { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <GroupUnitFields options={props} unit={form.data} onChange={(unit) => form.setData(unit)} />
                    {Object.values(form.errors).map((error) => (
                        <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                            {error}
                        </p>
                    ))}
                    <Button className="w-fit" loading={form.processing}>
                        Add unit
                    </Button>
                </form>
            </CardContent>
        </Card>
    );
}
