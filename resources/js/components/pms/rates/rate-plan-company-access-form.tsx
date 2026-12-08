import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type Option = { value: string; label: string };

export type RatePlanCompanySettings = {
    archived: boolean;
    companyAccess: string;
    companyMarket: string | null;
    companyAtDesk: boolean;
    companyInPortal: boolean;
    accessOptions: Option[];
    marketOptions: Option[];
    url: string;
};

export function RatePlanCompanyAccessForm({
    archived,
    companyAccess,
    companyMarket,
    companyAtDesk,
    companyInPortal,
    accessOptions,
    marketOptions,
    url,
}: RatePlanCompanySettings) {
    const [access, setAccess] = useState(companyAccess);
    const [market, setMarket] = useState(companyMarket ?? '');
    const [atDesk, setAtDesk] = useState(companyAtDesk);
    const [inPortal, setInPortal] = useState(companyInPortal);

    return (
        <Form
            action={url}
            method="put"
            className="grid gap-4"
            options={{ preserveScroll: true }}
            transform={() => ({
                company_access: access,
                company_market: market || null,
                company_at_desk: atDesk,
                company_in_portal: inPortal,
            })}
        >
            {({ errors, processing }) => (
                <>
                    {archived && <p className="text-sm text-muted-foreground">This rate plan is archived.</p>}
                    <div className="grid gap-1.5">
                        <Label htmlFor="company-access">Who can use this rate</Label>
                        <Select
                            name="company_access"
                            items={accessOptions}
                            value={access}
                            onValueChange={(value) => value !== null && setAccess(value)}
                            disabled={archived || processing}
                        >
                            <SelectTrigger id="company-access">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectPopup>
                                {accessOptions.map((option) => (
                                    <SelectItem key={option.value} value={option.value}>
                                        {option.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                    </div>
                    {access !== 'everyone' && (
                        <div className="grid gap-1.5">
                            <Label htmlFor="company-market">Market</Label>
                            <Select
                                name="company_market"
                                items={marketOptions}
                                value={market}
                                onValueChange={(value) => setMarket(value ?? '')}
                                disabled={archived || processing}
                            >
                                <SelectTrigger id="company-market" aria-describedby="company-market-hint">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {marketOptions.map((option) => (
                                        <SelectItem key={option.value} value={option.value}>
                                            {option.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                            <p id="company-market-hint" className="text-sm text-muted-foreground">
                                A market-specific rate is shown only to companies in that market.
                            </p>
                        </div>
                    )}
                    {access === 'all' && (
                        <fieldset className="grid gap-2" disabled={archived || processing}>
                            <legend className="mb-2 text-sm font-medium">Offered through</legend>
                            <Label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="company_at_desk"
                                    checked={atDesk}
                                    onChange={(event) => setAtDesk(event.target.checked)}
                                />
                                Front desk
                            </Label>
                            <Label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="company_in_portal"
                                    checked={inPortal}
                                    onChange={(event) => setInPortal(event.target.checked)}
                                />
                                Portal
                            </Label>
                        </fieldset>
                    )}
                    {Object.entries(errors).map(([field, message]) => (
                        <p key={field} role="alert" className="text-sm text-destructive-foreground">
                            {message}
                        </p>
                    ))}
                    {!archived && (
                        <div>
                            <Button type="submit" loading={processing} render={<BaseButton focusableWhenDisabled />}>
                                Save company access
                            </Button>
                        </div>
                    )}
                </>
            )}
        </Form>
    );
}
