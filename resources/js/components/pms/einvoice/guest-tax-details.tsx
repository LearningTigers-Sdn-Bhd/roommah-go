import { Form } from '@inertiajs/react';

import { CommissionField, FinanceFormErrors, FinanceSelect } from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export type GuestTaxProps = {
    action: string;
    hasTin: boolean;
    street: string | null;
    city: string | null;
    country: string | null;
    state: string | null;
    postcode: string | null;
    canEditDocument: boolean;
};

export function GuestTaxDetails({
    action,
    hasTin,
    street,
    city,
    country,
    state,
    postcode,
    canEditDocument,
}: GuestTaxProps) {
    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>E-invoice tax details</CardTitle>
                <CardDescription>
                    {hasTin
                        ? 'A tax number is saved. Leave it blank to keep it.'
                        : 'Enter the guest’s billing address and tax identification number.'}
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form action={action} method="put" resetOnSuccess={['tin', 'document_number']} className="grid gap-4">
                    {({ processing, errors }) => (
                        <>
                            <CommissionField
                                label="Tax identification number"
                                name="tin"
                                type="password"
                                autoComplete="off"
                            />
                            {canEditDocument && (
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <FinanceSelect label="Identity type" name="document_type">
                                        <option value="mykad">MyKad (NRIC)</option>
                                        <option value="passport">Passport</option>
                                    </FinanceSelect>
                                    <CommissionField
                                        label="Identity number"
                                        name="document_number"
                                        type="password"
                                        autoComplete="off"
                                    />
                                </div>
                            )}
                            <CommissionField label="Billing street address" name="street" defaultValue={street ?? ''} />
                            <div className="grid gap-3 sm:grid-cols-2">
                                <CommissionField label="City" name="city" defaultValue={city ?? ''} />
                                <CommissionField label="Postcode" name="postcode" defaultValue={postcode ?? ''} />
                                <CommissionField label="State" name="state" defaultValue={state ?? ''} />
                                <CommissionField
                                    label="Country code (e.g. MY)"
                                    name="country"
                                    defaultValue={country ?? ''}
                                    maxLength={2}
                                />
                            </div>
                            <FinanceFormErrors errors={errors} />
                            <Button type="submit" className="justify-self-start" disabled={processing}>
                                Save tax details
                            </Button>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
