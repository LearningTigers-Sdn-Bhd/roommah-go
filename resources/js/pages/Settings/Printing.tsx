import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

const switches = [
    { name: 'show_address', label: 'Address' },
    { name: 'show_contact', label: 'Phone and email' },
    { name: 'show_registration_number', label: 'Registration number' },
    { name: 'show_tin', label: 'Tax ID' },
] as const;

const prefixes = [
    { name: 'invoice_prefix', label: 'Invoice prefix' },
    { name: 'receipt_prefix', label: 'Receipt prefix' },
    { name: 'refund_prefix', label: 'Refund prefix' },
    { name: 'credit_note_prefix', label: 'Credit note prefix' },
] as const;

type Settings = Record<(typeof switches)[number]['name'], boolean> &
    Record<(typeof prefixes)[number]['name'], string> & { footer: string | null; payment_notes: string | null };
type Props = {
    property: { code: string; name: string };
    setting: Settings;
    header: { lines: string[]; footer: string | null };
};

export default function Printing({ property, setting, header }: Props) {
    return (
        <AppLayout title="Printing">
            <Head title="Printing settings" />
            <Link href={`/p/${property.code}/settings/property`} className="self-start text-sm underline">
                Property settings
            </Link>
            <div className="grid items-start gap-5 lg:grid-cols-2">
                <Card>
                    <CardContent>
                        <Form
                            key={JSON.stringify(setting)}
                            action={`/p/${property.code}/settings/printing`}
                            method="put"
                            className="flex flex-col gap-4"
                            transform={(data) => ({
                                ...data,
                                ...Object.fromEntries(switches.map(({ name }) => [name, data[name] === 'on'])),
                            })}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <fieldset className="grid gap-2">
                                        <legend className="mb-2 font-medium">Letterhead</legend>
                                        {switches.map(({ name, label }) => (
                                            <Label key={name} className="flex items-center gap-2">
                                                <input name={name} type="checkbox" defaultChecked={setting[name]} />
                                                {label}
                                            </Label>
                                        ))}
                                    </fieldset>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="print-footer">Footer text</Label>
                                        <textarea
                                            id="print-footer"
                                            name="footer"
                                            maxLength={500}
                                            defaultValue={setting.footer ?? ''}
                                            className="rounded-md border bg-background p-2 text-sm"
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="payment-notes">Payment notes</Label>
                                        <textarea
                                            id="payment-notes"
                                            name="payment_notes"
                                            maxLength={500}
                                            defaultValue={setting.payment_notes ?? ''}
                                            className="rounded-md border bg-background p-2 text-sm"
                                        />
                                        {errors.payment_notes && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors.payment_notes}
                                            </p>
                                        )}
                                    </div>
                                    <fieldset className="grid gap-3 sm:grid-cols-2">
                                        <legend className="mb-2 font-medium">Document numbers</legend>
                                        {prefixes.map(({ name, label }) => (
                                            <div key={name} className="flex flex-col gap-1.5">
                                                <Label htmlFor={name}>{label}</Label>
                                                <Input
                                                    id={name}
                                                    name={name}
                                                    defaultValue={setting[name]}
                                                    maxLength={12}
                                                    required
                                                />
                                                {errors[name] && (
                                                    <p role="alert" className="text-sm text-destructive-foreground">
                                                        {errors[name]}
                                                    </p>
                                                )}
                                            </div>
                                        ))}
                                    </fieldset>
                                    <p className="text-sm text-muted-foreground">
                                        New documents use the configured prefix. For example, {setting.invoice_prefix}-
                                        {property.code}-00001.
                                    </p>
                                    <Button type="submit" loading={processing} className="self-start">
                                        Save printing settings
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Current letterhead</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-1 text-sm">
                        <p className="font-semibold">{property.name}</p>
                        {header.lines.map((line, i) => (
                            <p key={i}>{line}</p>
                        ))}
                        {header.footer && <p className="mt-3 border-t pt-3">{header.footer}</p>}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
