import { Form } from '@inertiajs/react';

import { CreditOverrideField } from '@/components/pms/stays/credit-override-field';
import { Button } from '@/components/ui/button';

export type BookingCompanyOption = { id: number; name: string };

export function CompanySelect({
    companies,
    value,
    onChange,
}: {
    companies: BookingCompanyOption[];
    value?: string;
    onChange?: (value: string) => void;
}) {
    return (
        <label className="grid gap-1.5 text-sm">
            Company
            <select
                className="h-9 rounded-md border border-input bg-background px-2"
                name="company_id"
                value={onChange ? value : undefined}
                defaultValue={onChange ? undefined : value}
                onChange={onChange ? (event) => onChange(event.target.value) : undefined}
            >
                <option value="">None</option>
                {companies.map((company) => (
                    <option key={company.id} value={company.id}>
                        {company.name}
                    </option>
                ))}
                {value && !companies.some((company) => String(company.id) === value) && (
                    <option value={value} disabled>
                        Suspended company
                    </option>
                )}
            </select>
        </label>
    );
}

export function UpdateBookingCompany({
    companyId,
    companies,
    url,
    canOverrideCredit = false,
}: {
    companyId?: number | null;
    companies: BookingCompanyOption[];
    url: string;
    canOverrideCredit?: boolean;
}) {
    if (!companyId && companies.length === 0) return null;
    return (
        <Form
            action={url}
            method="put"
            className="flex max-w-xl flex-wrap items-end gap-2"
            options={{ preserveScroll: true }}
        >
            {({ processing, errors }) => (
                <>
                    <CompanySelect companies={companies} value={companyId ? String(companyId) : ''} />
                    <CreditOverrideField error={errors.credit_override_reason} canOverride={canOverrideCredit} />
                    <Button size="sm" variant="outline" loading={processing}>
                        Save company
                    </Button>
                    {errors.company_id && (
                        <p role="alert" className="text-sm text-destructive-foreground">
                            {errors.company_id}
                        </p>
                    )}
                </>
            )}
        </Form>
    );
}
