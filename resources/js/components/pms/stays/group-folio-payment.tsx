import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

export type GroupPaymentMethod = { id: number; name: string; type: string };

export function GroupPayment({
    folio,
    groupUrl,
    methods,
}: {
    folio: { id: number };
    groupUrl: string;
    methods: GroupPaymentMethod[];
}) {
    const [key, setKey] = useState(() => crypto.randomUUID());
    return (
        <details className="rounded-md border p-3">
            <summary className="cursor-pointer text-sm font-medium">Record payment</summary>
            <Form
                action={`${groupUrl}/folios/${folio.id}/payments`}
                className="mt-3 grid max-w-xl gap-3"
                method="post"
                resetOnSuccess
                onSuccess={() => setKey(crypto.randomUUID())}
            >
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="idempotency_key" value={key} />
                        <input type="hidden" name="purpose" value="advance" />
                        <label className="grid gap-1.5 text-sm">
                            Amount
                            <Input name="amount" type="number" min="0.01" step="0.01" required />
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Payment method
                            <select
                                name="payment_method_id"
                                className="h-9 rounded-md border border-input bg-background px-2"
                            >
                                <option value="">Cash</option>
                                {methods
                                    .filter((method) =>
                                        ['cash', 'card', 'bank_transfer', 'e_wallet'].includes(method.type),
                                    )
                                    .map((method) => (
                                        <option key={method.id} value={method.id}>
                                            {method.name}
                                        </option>
                                    ))}
                            </select>
                        </label>
                        <label className="grid gap-1.5 text-sm">
                            Reference
                            <Input name="reference" maxLength={100} />
                        </label>
                        {Object.values(errors).map((error) => (
                            <p role="alert" className="text-sm text-destructive-foreground" key={error}>
                                {error}
                            </p>
                        ))}
                        <Button className="w-fit" loading={processing}>
                            Record payment
                        </Button>
                    </>
                )}
            </Form>
        </details>
    );
}
