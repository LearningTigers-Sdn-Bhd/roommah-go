import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';

export type TaxOption = { id: number; name: string; enabled: boolean };

type Props = { url: string; taxes: TaxOption[]; selected: number[]; label: string };

export function TaxLinks({ url, taxes, selected, label }: Props) {
    const names = taxes.filter((tax) => selected.includes(tax.id)).map((tax) => tax.name);
    return (
        <details className="text-sm">
            <summary className="cursor-pointer">{names.length > 0 ? names.join(', ') : 'No taxes'}</summary>
            <Form action={url} method="put" className="mt-2 grid gap-1.5" options={{ preserveScroll: true }}>
                {({ processing, errors }) => (
                    <fieldset className="grid gap-1.5">
                        <legend className="sr-only">{label}</legend>
                        {taxes.map((tax) => (
                            <label key={tax.id} className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    name="tax_ids[]"
                                    value={tax.id}
                                    defaultChecked={selected.includes(tax.id)}
                                />
                                {tax.name}
                                {!tax.enabled && <span className="text-muted-foreground">(disabled)</span>}
                            </label>
                        ))}
                        {errors.tax_ids && (
                            <p role="alert" className="text-destructive-foreground">
                                {errors.tax_ids}
                            </p>
                        )}
                        <Button size="sm" className="w-fit" loading={processing}>
                            Save taxes
                        </Button>
                    </fieldset>
                )}
            </Form>
        </details>
    );
}
