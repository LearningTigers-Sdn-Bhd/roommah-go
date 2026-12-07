import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type Terms = { percent: number; hours: number; days: number };
type Company = {
    id: number;
    name: string;
    contact_email: string | null;
    status: 'active' | 'suspended';
    direct_bill_enabled: boolean;
    payment_schedule_enabled: boolean;
    agent_deposit_percent: number | null;
    agent_deposit_hours: number | null;
    agent_full_payment_days: number | null;
};

type Props = { terms: Terms; companies: Company[]; url: string; companiesUrl: string; cataloguesUrl: string };

export default function AgentPayments({ terms, companies, url, companiesUrl, cataloguesUrl }: Props) {
    return (
        <AppLayout
            title="Agent payments"
            actions={
                <Link href={cataloguesUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to catalogues
                </Link>
            }
        >
            <Head title="Agent payments" />
            <Card>
                <CardHeader>
                    <CardTitle>Property payment terms</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form action={url} method="put" className="grid max-w-xl gap-3">
                        {({ errors, processing }) => (
                            <>
                                <Term name="percent" label="Deposit (%)" max={100} value={terms.percent} required />
                                <Term
                                    name="hours"
                                    label="Deposit due within (hours)"
                                    max={8760}
                                    value={terms.hours}
                                    required
                                />
                                <Term
                                    name="days"
                                    label="Full payment (days before arrival)"
                                    max={365}
                                    value={terms.days}
                                    required
                                />
                                {errors.percent && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.percent}
                                    </p>
                                )}
                                <Button className="w-fit" loading={processing}>
                                    Save property terms
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardTitle>Companies</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-4">
                    <CompanyForm terms={terms} url={companiesUrl} />
                    {companies.map((company) => (
                        <CompanyForm
                            key={company.id}
                            company={company}
                            terms={terms}
                            url={`${companiesUrl}/${company.id}`}
                        />
                    ))}
                </CardContent>
            </Card>
        </AppLayout>
    );
}

function CompanyForm({ company, terms, url }: { company?: Company; terms: Terms; url: string }) {
    const [direct, setDirect] = useState(company?.direct_bill_enabled ?? true);
    const [schedule, setSchedule] = useState(company?.payment_schedule_enabled ?? true);
    return (
        <details className="rounded-md border p-3">
            <summary className="cursor-pointer text-sm font-medium">
                {company ? `${company.name} · ${company.status}` : 'Add company'}
            </summary>
            <Form
                className="mt-3 grid max-w-xl gap-3"
                action={url}
                method={company ? 'put' : 'post'}
                transform={(data) => ({ ...data, direct_bill_enabled: direct, payment_schedule_enabled: schedule })}
                options={{ preserveScroll: true }}
            >
                {({ errors, processing }) => (
                    <>
                        <label className="grid gap-1.5 text-sm">
                            Company name
                            <Input name="name" maxLength={200} required defaultValue={company?.name} />
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Contact email
                            <Input name="contact_email" type="email" defaultValue={company?.contact_email ?? ''} />
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Status
                            <select
                                name="status"
                                className="h-9 rounded-md border border-input bg-background px-2"
                                defaultValue={company?.status ?? 'active'}
                            >
                                <option value="active">Active</option>
                                <option value="suspended">Suspended</option>
                            </select>
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            How the company pays
                            <select
                                className="h-9 rounded-md border border-input bg-background px-2"
                                value={direct ? 'direct' : 'booking'}
                                onChange={(event) => setDirect(event.target.value === 'direct')}
                            >
                                <option value="direct">Direct billing</option>
                                <option value="booking">Pay per booking</option>
                            </select>
                        </label>
                        <label className="flex gap-2 text-sm" hidden={direct}>
                            <input
                                type="checkbox"
                                checked={schedule}
                                onChange={(event) => setSchedule(event.target.checked)}
                            />
                            Payment schedule
                        </label>
                        <div className="grid gap-3" hidden={direct || !schedule}>
                            <Term
                                name="agent_deposit_percent"
                                label="Deposit (%)"
                                max={100}
                                value={company?.agent_deposit_percent}
                                placeholder={terms.percent}
                            />
                            <Term
                                name="agent_deposit_hours"
                                label="Deposit due within (hours)"
                                max={8760}
                                value={company?.agent_deposit_hours}
                                placeholder={terms.hours}
                            />
                            <Term
                                name="agent_full_payment_days"
                                label="Full payment (days before arrival)"
                                max={365}
                                value={company?.agent_full_payment_days}
                                placeholder={terms.days}
                            />
                        </div>
                        {Object.values(errors).map((error) => (
                            <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                {error}
                            </p>
                        ))}
                        <Button className="w-fit" loading={processing}>
                            {company ? 'Save company' : 'Create company'}
                        </Button>
                    </>
                )}
            </Form>
        </details>
    );
}

function Term({
    label,
    name,
    max,
    value,
    placeholder,
    required,
}: {
    label: string;
    name: string;
    max: number;
    value?: number | null;
    placeholder?: number;
    required?: boolean;
}) {
    return (
        <label className="grid gap-1.5 text-sm">
            {label}
            <Input
                name={name}
                type="number"
                min="1"
                max={max}
                step="1"
                defaultValue={value ?? ''}
                placeholder={placeholder?.toString()}
                required={required}
            />
        </label>
    );
}
