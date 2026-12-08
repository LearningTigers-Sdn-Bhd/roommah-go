import { Head, Link, useForm } from '@inertiajs/react';
import { CreditOverrideField } from '@/components/pms/stays/credit-override-field';
import { CompanySelect } from '@/components/pms/stays/booking-company';
import { useRef } from 'react';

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
import { AppLayout } from '@/layouts/app-layout';

type Props = GroupBookingOptions & { canOverrideCredit: boolean; guests: { id: number; name: string }[] };

export default function Create(props: Props) {
    const nextId = useRef(2);
    const form = useForm({
        booker_id: '',
        name: '',
        billing_mode: 'each_pays',
        company_id: '',
        credit_override_reason: '',
        units: [{ id: 1, fields: newGroupUnit(props.today) }],
    });
    const { credit_override_reason: creditError, ...otherErrors } = form.errors;
    const errors = Object.values(otherErrors);

    return (
        <AppLayout
            title="New group booking"
            actions={
                <Link className={buttonVariants({ variant: 'outline' })} href={props.staysUrl}>
                    Back to stays
                </Link>
            }
        >
            <Head title="New group booking" />
            <form
                className="grid max-w-3xl gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.transform((data) => ({
                        ...data,
                        booker_id: Number(data.booker_id),
                        company_id: data.company_id ? Number(data.company_id) : null,
                        units: data.units.map((unit) => groupUnitBody(unit.fields)),
                    }));
                    form.post(props.storeUrl);
                }}
            >
                <Card>
                    <CardHeader>
                        <CardTitle>Group details</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-3 sm:grid-cols-2">
                        {props.companies.length > 0 && (
                            <CompanySelect
                                companies={props.companies}
                                value={form.data.company_id}
                                onChange={(value) => {
                                    form.clearErrors('credit_override_reason');
                                    form.setData((data) => ({
                                        ...data,
                                        company_id: value,
                                        credit_override_reason: '',
                                        billing_mode:
                                            value && data.billing_mode === 'each_pays'
                                                ? 'master_pays'
                                                : data.billing_mode,
                                    }));
                                }}
                            />
                        )}
                        {creditError && (
                            <div className="sm:col-span-2">
                                <CreditOverrideField
                                    error={creditError}
                                    canOverride={props.canOverrideCredit}
                                    value={form.data.credit_override_reason}
                                    onChange={(reason) => form.setData('credit_override_reason', reason)}
                                />
                            </div>
                        )}
                        <label className="grid gap-1.5 text-sm">
                            Booker
                            <select
                                className={groupSelectClass}
                                required
                                value={form.data.booker_id}
                                onChange={(e) => form.setData('booker_id', e.target.value)}
                            >
                                <option value="">Select a guest</option>
                                {props.guests.map((guest) => (
                                    <option key={guest.id} value={guest.id}>
                                        {guest.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Group name (optional)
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
                    </CardContent>
                </Card>
                {form.data.units.map((unit, i) => (
                    <Card key={unit.id}>
                        <CardHeader className="flex flex-row items-center justify-between">
                            <CardTitle>Unit {i + 1}</CardTitle>
                            {form.data.units.length > 1 && (
                                <Button
                                    type="button"
                                    variant="ghost"
                                    onClick={() =>
                                        form.setData(
                                            'units',
                                            form.data.units.filter((item) => item.id !== unit.id),
                                        )
                                    }
                                >
                                    Remove unit
                                </Button>
                            )}
                        </CardHeader>
                        <CardContent>
                            <GroupUnitFields
                                options={props}
                                unit={unit.fields}
                                onChange={(fields) =>
                                    form.setData(
                                        'units',
                                        form.data.units.map((item) =>
                                            item.id === unit.id ? { ...item, fields } : item,
                                        ),
                                    )
                                }
                            />
                        </CardContent>
                    </Card>
                ))}
                {errors.length > 0 && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {errors.join(' ')}
                    </p>
                )}
                <div className="flex gap-2">
                    <Button
                        type="button"
                        variant="outline"
                        disabled={form.data.units.length >= 50}
                        onClick={() =>
                            form.setData('units', [
                                ...form.data.units,
                                { id: nextId.current++, fields: newGroupUnit(props.today) },
                            ])
                        }
                    >
                        Add unit
                    </Button>
                    <Button type="submit" loading={form.processing}>
                        Create booking
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
