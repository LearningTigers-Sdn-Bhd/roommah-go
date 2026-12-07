import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

export type OpeningBalance = { amount: string; legacyNumber: string; url: string };

export function OpeningBalanceCard({ opening }: { opening: OpeningBalance | null }) {
    if (!opening) return null;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Opening balance</CardTitle>
                <CardDescription>
                    Carry the balance over from the old system's folio. Use a minus amount for money the guest already
                    paid. Open for the first 60 days after go-live.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form
                    action={opening.url}
                    method="put"
                    className="grid max-w-md gap-3 sm:grid-cols-2"
                    options={{ preserveScroll: true }}
                >
                    {({ processing, errors }) => (
                        <>
                            <label className="grid gap-1.5 text-sm">
                                Amount
                                <Input name="amount" inputMode="decimal" defaultValue={opening.amount} required />
                            </label>
                            <label className="grid gap-1.5 text-sm">
                                Old folio number
                                <Input name="legacy_number" maxLength={40} defaultValue={opening.legacyNumber} />
                            </label>
                            {errors.amount && (
                                <p role="alert" className="text-sm text-destructive-foreground sm:col-span-2">
                                    {errors.amount}
                                </p>
                            )}
                            <Button className="w-fit" loading={processing}>
                                Save opening balance
                            </Button>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
