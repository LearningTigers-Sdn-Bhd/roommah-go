import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { PortalLayout, usePortalProperty } from '@/layouts/portal-layout';
import type { EnumOption } from '@/types/pms';

const sections = [
    [
        'Contact',
        [
            ['contact_email', 'Email', 'email'],
            ['contact_phone', 'Phone', 'tel'],
        ],
    ],
    [
        'Tax numbers',
        [
            ['brn', 'Business registration number'],
            ['tin', 'Tax identification number'],
            ['sst_registration_number', 'SST registration number'],
        ],
    ],
    [
        'Billing address',
        [
            ['billing_address_line1', 'Address line 1'],
            ['billing_address_line2', 'Address line 2'],
            ['billing_city', 'City'],
            ['billing_state_code', 'State'],
            ['billing_postal_code', 'Postal code'],
        ],
    ],
] as const;
type Profile = Record<string, string | null> & { profile_managed_by_company: boolean };

export default function Company({
    name,
    status,
    companyType,
    profile,
    countries,
}: {
    name: string;
    status: string;
    companyType: string;
    profile: Profile;
    countries: EnumOption[];
}) {
    const { base } = usePortalProperty();
    return (
        <PortalLayout title="Company details">
            <p className="text-sm">
                <strong>{name}</strong> · {companyType} · {status}
            </p>
            <Form action={base + '/company'} method="put" className="grid gap-4 lg:grid-cols-3">
                {({ errors, processing }) => (
                    <>
                        <div className="flex flex-col gap-4 rounded-lg border bg-card p-4 lg:col-span-2">
                            {sections.map(([title, fields]) => (
                                <fieldset className="grid gap-3 sm:grid-cols-2" key={title}>
                                    <legend className="mb-2 font-semibold">{title}</legend>
                                    {fields.map(([key, label, type]) => (
                                        <label key={key} className="flex flex-col gap-1 text-sm">
                                            {label}
                                            <Input name={key} type={type ?? 'text'} defaultValue={profile[key] ?? ''} />
                                            {errors[key] && (
                                                <span role="alert" className="text-destructive">
                                                    {errors[key]}
                                                </span>
                                            )}
                                        </label>
                                    ))}
                                </fieldset>
                            ))}
                            <div className="flex flex-col gap-1 text-sm">
                                <span id="billing-country-label">Billing country</span>
                                <Select
                                    name="billing_country_code"
                                    items={countries}
                                    defaultValue={profile.billing_country_code}
                                >
                                    <SelectTrigger aria-labelledby="billing-country-label">
                                        <SelectValue placeholder="Choose a country" />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        <SelectItem value={null}>No country</SelectItem>
                                        {countries.map((country) => (
                                            <SelectItem value={country.value} key={country.value}>
                                                {country.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <Button type="submit" loading={processing} className="self-start">
                                Save company details
                            </Button>
                        </div>
                        <label className="flex items-start gap-2 self-start rounded-lg border bg-card p-4 text-sm">
                            <input
                                name="profile_managed_by_company"
                                value="true"
                                type="checkbox"
                                defaultChecked={profile.profile_managed_by_company}
                            />
                            Only we manage our tax and billing details
                        </label>
                    </>
                )}
            </Form>
        </PortalLayout>
    );
}
