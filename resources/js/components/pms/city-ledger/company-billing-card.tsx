import { Form } from '@inertiajs/react';
import { useState } from 'react';

import type { CompanyDetail, CompanyUrls, EnumOption } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export function CompanyBillingCard({
    company,
    countries,
    canManage,
    urls,
}: {
    company: CompanyDetail;
    countries: EnumOption[];
    canManage: boolean;
    urls: CompanyUrls;
}) {
    const [country, setCountry] = useState(company.billingCountryCode ?? '');
    const countryItems = [{ value: '', label: 'Not set' }, ...countries];
    const locked = !canManage || company.profileManagedByCompany;

    return (
        <Card>
            <CardHeader>
                <CardTitle>Tax numbers and billing address</CardTitle>
                <CardDescription>
                    {company.profileManagedByCompany
                        ? 'The company manages these details in the company portal.'
                        : 'Printed on AR invoices and used for e-invoicing.'}
                </CardDescription>
            </CardHeader>
            <CardContent>
                {company.profileManagedByCompany ? (
                    <div className="grid max-w-2xl gap-4">
                        <div className="grid gap-4 sm:grid-cols-3">
                            <div className="grid gap-1.5">
                                <Label htmlFor="ro-brn">BRN</Label>
                                <Input id="ro-brn" readOnly disabled value={company.brn ?? ''} />
                            </div>
                            <div className="grid gap-1.5">
                                <Label htmlFor="ro-tin">TIN</Label>
                                <Input id="ro-tin" readOnly disabled value={company.tin ?? ''} />
                            </div>
                            <div className="grid gap-1.5">
                                <Label htmlFor="ro-sst">SST number</Label>
                                <Input id="ro-sst" readOnly disabled value={company.sstRegistrationNumber ?? ''} />
                            </div>
                        </div>
                        <div className="grid gap-1.5">
                            <Label htmlFor="ro-address">Billing address</Label>
                            <textarea
                                id="ro-address"
                                readOnly
                                disabled
                                rows={3}
                                value={company.billingAddress}
                                className="w-full rounded-md border bg-muted/50 px-3 py-2 text-sm"
                            />
                        </div>
                    </div>
                ) : (
                    <Form
                        action={urls.saveBill}
                        method="put"
                        transform={(data) => ({ ...data, billing_country_code: country || null })}
                        className="grid max-w-2xl gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="grid gap-4 sm:grid-cols-3">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-brn">BRN</Label>
                                        <Input
                                            id="bill-brn"
                                            name="brn"
                                            disabled={locked}
                                            defaultValue={company.brn ?? ''}
                                        />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-tin">TIN</Label>
                                        <Input
                                            id="bill-tin"
                                            name="tin"
                                            disabled={locked}
                                            defaultValue={company.tin ?? ''}
                                        />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-sst">SST number</Label>
                                        <Input
                                            id="bill-sst"
                                            name="sst_registration_number"
                                            disabled={locked}
                                            defaultValue={company.sstRegistrationNumber ?? ''}
                                        />
                                    </div>
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="bill-l1">Address line 1</Label>
                                    <Input
                                        id="bill-l1"
                                        name="billing_address_line1"
                                        disabled={locked}
                                        defaultValue={company.billingAddressLine1 ?? ''}
                                    />
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="bill-l2">Address line 2</Label>
                                    <Input
                                        id="bill-l2"
                                        name="billing_address_line2"
                                        disabled={locked}
                                        defaultValue={company.billingAddressLine2 ?? ''}
                                    />
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-city">City</Label>
                                        <Input
                                            id="bill-city"
                                            name="billing_city"
                                            disabled={locked}
                                            defaultValue={company.billingCity ?? ''}
                                        />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-postal">Postcode</Label>
                                        <Input
                                            id="bill-postal"
                                            name="billing_postal_code"
                                            disabled={locked}
                                            defaultValue={company.billingPostalCode ?? ''}
                                        />
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-state">State</Label>
                                        <Input
                                            id="bill-state"
                                            name="billing_state_code"
                                            disabled={locked}
                                            defaultValue={company.billingStateCode ?? ''}
                                        />
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="bill-country">Country</Label>
                                        <Select
                                            name="billing_country_code"
                                            items={countryItems}
                                            value={country}
                                            disabled={locked}
                                            onValueChange={(v) => setCountry(v ?? '')}
                                        >
                                            <SelectTrigger id="bill-country">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {countryItems.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.billing_country_code && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.billing_country_code}
                                            </p>
                                        )}
                                    </div>
                                </div>
                                {canManage && (
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Save billing details
                                        </Button>
                                    </div>
                                )}
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
