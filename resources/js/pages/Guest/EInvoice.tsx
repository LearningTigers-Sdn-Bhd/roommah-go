import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { GuestLayout } from '@/layouts/guest-layout';

type Props = {
    propertyName: string;
    stayUrl: string;
    submitUrl: string;
    state: { canRequest: boolean; status?: string; verificationUrl?: string };
    idTypes: { value: string; label: string }[];
};

const buyerFields = [
    { name: 'name', label: 'Buyer name', required: true, max: 200 },
    { name: 'id_value', label: 'MyKad or passport number', required: true, max: 40 },
    { name: 'tin', label: 'Tax identification number (TIN)', max: 20 },
    { name: 'address', label: 'Address', max: 150 },
    { name: 'city', label: 'City', required: true, max: 50 },
    { name: 'postcode', label: 'Postcode', max: 15 },
    { name: 'country_code', label: 'Two-letter country code (e.g. MY)', required: true, max: 2 },
    { name: 'state_code', label: 'State code for a Malaysian address (e.g. 13 for Sarawak)', max: 2 },
    { name: 'email', label: 'Email (optional)', type: 'email', max: 120 },
    { name: 'phone', label: 'Phone (optional)', type: 'tel', max: 30 },
];

export default function GuestEInvoice({ propertyName, stayUrl, submitUrl, state, idTypes }: Props) {
    return (
        <GuestLayout propertyName={propertyName} subtitle="E-invoice">
            <Head title={`E-invoice · ${propertyName}`} />
            <Link href={stayUrl} className={buttonVariants({ variant: 'outline' })}>
                Back to your stay
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>{state.canRequest ? 'Request an e-invoice' : 'Your e-invoice'}</CardTitle>
                </CardHeader>
                <CardContent>
                    {state.status && <p className="text-sm">{state.status}</p>}
                    {state.verificationUrl && (
                        <a
                            className={buttonVariants({ variant: 'outline' })}
                            href={state.verificationUrl}
                            rel="noreferrer"
                            target="_blank"
                        >
                            View in MyInvois
                        </a>
                    )}
                    {state.canRequest && (
                        <Form action={submitUrl} method="post" className="flex flex-col gap-4">
                            {({ processing, errors }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <Label htmlFor="id_type">Identity document</Label>
                                        <Select name="id_type" items={idTypes} defaultValue={idTypes[0]?.value}>
                                            <SelectTrigger id="id_type">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {idTypes.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.id_type && <p className="text-sm text-destructive">{errors.id_type}</p>}
                                    </div>
                                    {buyerFields.map((field) => (
                                        <div className="flex flex-col gap-1" key={field.name}>
                                            <Label htmlFor={field.name}>{field.label}</Label>
                                            <Input
                                                id={field.name}
                                                name={field.name}
                                                type={field.type}
                                                required={field.required}
                                                maxLength={field.max}
                                                autoComplete="off"
                                            />
                                            {errors[field.name] && (
                                                <p className="text-sm text-destructive">{errors[field.name]}</p>
                                            )}
                                        </div>
                                    ))}
                                    {errors.einvoice && (
                                        <p role="alert" className="text-sm text-destructive">
                                            {errors.einvoice}
                                        </p>
                                    )}
                                    <Button className="self-start" type="submit" loading={processing}>
                                        Submit request
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
        </GuestLayout>
    );
}
