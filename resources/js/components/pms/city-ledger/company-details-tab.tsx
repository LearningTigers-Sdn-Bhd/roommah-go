import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { CompanyBillingCard } from '@/components/pms/city-ledger/company-billing-card';
import type { CompanyDetail, CompanyUrls, EnumOption } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export function CompanyDetailsTab({
    company,
    types,
    markets,
    countries,
    canManage,
    urls,
}: {
    company: CompanyDetail;
    types: EnumOption[];
    markets: EnumOption[];
    countries: EnumOption[];
    canManage: boolean;
    urls: CompanyUrls;
}) {
    const [type, setType] = useState(company.type);
    const [market, setMarket] = useState(company.market ?? '');
    const marketItems = [{ value: '', label: 'Not set' }, ...markets];

    return (
        <div className="grid gap-5">
            <Card>
                <CardHeader>
                    <CardTitle>Company details</CardTitle>
                    <CardDescription>Not set for market: only plans open to every market show.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={urls.saveDetail}
                        method="put"
                        transform={(data) => ({ ...data, type, market: market || null })}
                        className="grid max-w-2xl gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="co-name">Company name</Label>
                                    <Input
                                        id="co-name"
                                        name="name"
                                        maxLength={200}
                                        required
                                        disabled={!canManage}
                                        defaultValue={company.name}
                                    />
                                    {errors.name && (
                                        <p role="alert" className="text-xs text-destructive-foreground">
                                            {errors.name}
                                        </p>
                                    )}
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="co-type">Type</Label>
                                        <Select
                                            name="type"
                                            items={types}
                                            value={type}
                                            disabled={!canManage}
                                            onValueChange={(v) => v && setType(v)}
                                        >
                                            <SelectTrigger id="co-type">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {types.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.type && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.type}
                                            </p>
                                        )}
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="co-market">Market</Label>
                                        <Select
                                            name="market"
                                            items={marketItems}
                                            value={market}
                                            disabled={!canManage}
                                            onValueChange={(v) => setMarket(v ?? '')}
                                        >
                                            <SelectTrigger id="co-market">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {marketItems.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.market && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.market}
                                            </p>
                                        )}
                                    </div>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="co-email">Contact email</Label>
                                        <Input
                                            id="co-email"
                                            name="contact_email"
                                            type="email"
                                            disabled={!canManage}
                                            defaultValue={company.contactEmail ?? ''}
                                        />
                                        {errors.contact_email && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.contact_email}
                                            </p>
                                        )}
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="co-phone">Contact phone</Label>
                                        <Input
                                            id="co-phone"
                                            name="contact_phone"
                                            type="tel"
                                            disabled={!canManage}
                                            defaultValue={company.contactPhone ?? ''}
                                        />
                                        {errors.contact_phone && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.contact_phone}
                                            </p>
                                        )}
                                    </div>
                                </div>
                                {canManage && (
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Save details
                                        </Button>
                                    </div>
                                )}
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <CompanyBillingCard company={company} countries={countries} canManage={canManage} urls={urls} />
        </div>
    );
}
