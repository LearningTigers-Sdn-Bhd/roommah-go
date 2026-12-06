import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type GroupQuery = {
    from: string;
    to: string;
    months: number;
    tab: string;
    report: string;
    property: string;
    search: string;
    status: string;
    page: number;
    group: string;
};
export type GroupProperty = { code: string; name: string };
export type GroupReport = { key: string; title: string; days: number };

export function GroupFilters({
    path,
    surface,
    query,
    properties,
    reports,
}: {
    path: string;
    surface: string;
    query: GroupQuery;
    properties: GroupProperty[];
    reports: GroupReport[];
}) {
    const forecast = surface === 'forecast';
    const dateOnly = surface === 'property-reports' && reports.find((r) => r.key === query.report)?.days === 1;
    const propertyOptions = [
        { value: '', label: 'All properties' },
        ...properties.map((p) => ({ value: p.code, label: p.name })),
    ];
    return (
        <Form method="get" action={path} className="flex flex-wrap items-end gap-3">
            {({ processing, errors }) => (
                <>
                    <Field
                        name="from"
                        label={dateOnly ? 'Date' : 'From'}
                        type={forecast ? 'month' : 'date'}
                        value={query.from}
                    />
                    {!forecast && !dateOnly && <Field name="to" label="To" type="date" value={query.to} />}
                    {forecast && (
                        <Field name="months" label="Months" type="number" min={1} max={24} value={query.months} />
                    )}
                    <GroupSelect label="Property" name="property" options={propertyOptions} value={query.property} />
                    {surface === 'reports' && (
                        <GroupSelect
                            label="View"
                            name="tab"
                            value={query.tab}
                            options={[
                                { value: '', label: 'By property' },
                                { value: 'date', label: 'By date' },
                                { value: 'bookings', label: 'Booking changes' },
                            ]}
                        />
                    )}
                    {surface === 'property-reports' && (
                        <GroupSelect
                            label="Report"
                            name="report"
                            value={query.report}
                            options={reports.map((r) => ({ value: r.key, label: r.title }))}
                        />
                    )}
                    {surface === 'reservations' && (
                        <>
                            <Field name="search" label="Search reservations" type="search" value={query.search} />
                            <GroupSelect
                                name="status"
                                label="Status"
                                value={query.status}
                                options={[
                                    { value: '', label: 'All statuses' },
                                    { value: 'confirmed', label: 'Confirmed' },
                                    { value: 'checked_in', label: 'Checked in' },
                                    { value: 'checked_out', label: 'Checked out' },
                                    { value: 'cancelled', label: 'Cancelled' },
                                    { value: 'no_show', label: 'No-show' },
                                ]}
                            />
                        </>
                    )}
                    <Button type="submit" size="sm" loading={processing}>
                        Apply
                    </Button>
                    {errors.from && (
                        <p role="alert" className="w-full text-sm text-destructive">
                            {errors.from}
                        </p>
                    )}
                </>
            )}
        </Form>
    );
}

function Field({
    name,
    label,
    type,
    value,
    min,
    max,
}: {
    name: string;
    label: string;
    type: string;
    value: string | number;
    min?: number;
    max?: number;
}) {
    return (
        <div className="grid gap-1">
            <Label htmlFor={name}>{label}</Label>
            <Input name={name} id={name} type={type} defaultValue={value} min={min} max={max} />
        </div>
    );
}

function GroupSelect({
    name,
    label,
    value,
    options,
}: {
    name: string;
    label: string;
    value: string;
    options: { value: string; label: string }[];
}) {
    return (
        <div className="grid gap-1">
            <Label htmlFor={name}>{label}</Label>
            <Select name={name} defaultValue={value} items={options}>
                <SelectTrigger id={name}>
                    <SelectValue placeholder={label} />
                </SelectTrigger>
                <SelectPopup>
                    {options.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}
