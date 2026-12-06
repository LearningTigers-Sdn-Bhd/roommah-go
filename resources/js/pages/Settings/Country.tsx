import { Form, Head, Link } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Dialog, DialogDescription, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    property: { code: string; country_code: string; currency: string };
    timeZone: string;
    preview: {
        locked: boolean;
        started: boolean;
        taxes: number;
        payment_methods: number;
        charge_items: number;
        rate_plans: number;
        rate_overrides: number;
        terms: number;
    };
};

const formId = 'property-country-form';

export default function Country({ property, timeZone, preview }: Props) {
    const [country, setCountry] = useState(property.country_code);
    const [showConfirm, setShowConfirm] = useState(false);
    const confirmed = useRef(false);
    const changed = country.trim().toUpperCase() !== property.country_code;

    function confirm() {
        confirmed.current = true;
        setShowConfirm(false);
        const form = document.getElementById(formId);
        if (form instanceof HTMLFormElement) form.requestSubmit();
    }

    return (
        <AppLayout title="Country and currency">
            <Head title="Country and currency" />
            <Link href={`/p/${property.code}/settings/property`} className="self-start text-sm underline">
                Property settings
            </Link>
            <Card className="max-w-xl">
                <CardContent>
                    {preview.locked ? (
                        <p>
                            {property.country_code} · {property.currency} · {timeZone}. This property’s country is
                            locked.
                        </p>
                    ) : (
                        <Form
                            id={formId}
                            action={`/p/${property.code}/settings/country`}
                            method="put"
                            className="flex flex-col gap-4"
                            onBefore={() => {
                                if (changed && preview.started && !confirmed.current) {
                                    setShowConfirm(true);
                                    return false;
                                }
                            }}
                            onFinish={() => {
                                confirmed.current = false;
                            }}
                            transform={(data) => ({ ...data, confirm_country_change: confirmed.current })}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="property-country">Country code</Label>
                                        <Input
                                            id="property-country"
                                            name="country_code"
                                            minLength={2}
                                            maxLength={2}
                                            required
                                            value={country}
                                            onChange={(event) => setCountry(event.target.value.toUpperCase())}
                                        />
                                        {errors.country_code && <p role="alert">{errors.country_code}</p>}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="property-currency">Currency</Label>
                                        <Input
                                            key={String(changed)}
                                            id="property-currency"
                                            name="currency"
                                            maxLength={3}
                                            defaultValue={changed ? '' : property.currency}
                                            placeholder="Country default"
                                        />
                                        {errors.currency && <p role="alert">{errors.currency}</p>}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="property-zone">Time zone</Label>
                                        <Input
                                            key={`zone-${changed}`}
                                            id="property-zone"
                                            name="time_zone"
                                            maxLength={64}
                                            defaultValue={changed ? '' : timeZone}
                                            placeholder="Country default"
                                        />
                                        {errors.time_zone && <p role="alert">{errors.time_zone}</p>}
                                    </div>
                                    {errors.confirm_country_change && (
                                        <p role="alert">{errors.confirm_country_change}</p>
                                    )}
                                    <Button type="submit" loading={processing} className="self-start">
                                        Save country settings
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
            <Dialog open={showConfirm} onOpenChange={setShowConfirm}>
                <DialogPopup>
                    <DialogHeader>
                        <DialogTitle>Change country to {country}?</DialogTitle>
                        <DialogDescription>
                            Taxes, payment methods, prices, charge items and terms reset to fit the new country. Your
                            units, rate plans and team stay.
                        </DialogDescription>
                    </DialogHeader>
                    <DialogPanel className="flex flex-col gap-3">
                        <ul className="list-disc pl-5 text-sm">
                            <li>
                                {preview.taxes} taxes, {preview.payment_methods} payment methods and{' '}
                                {preview.charge_items} charge items
                            </li>
                            <li>
                                {preview.rate_plans} rate plans with {preview.rate_overrides} daily price overrides
                            </li>
                            <li>{preview.terms} versions of the registration terms</li>
                        </ul>
                        <div className="flex gap-2">
                            <Button variant="destructive" onClick={confirm}>
                                Change country
                            </Button>
                            <Button variant="outline" onClick={() => setShowConfirm(false)}>
                                Cancel
                            </Button>
                        </div>
                    </DialogPanel>
                </DialogPopup>
            </Dialog>
        </AppLayout>
    );
}
