import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PublicLayout } from '@/layouts/public-layout';

const fields = [
    {
        name: 'property_name',
        label: 'Property or business name',
        type: 'text',
        maxLength: 150,
        autoComplete: 'organization',
    },
    { name: 'location', label: 'Property location', type: 'text', maxLength: 255, autoComplete: 'address-level2' },
    { name: 'name', label: 'Your name', type: 'text', maxLength: 120, autoComplete: 'name' },
    { name: 'email', label: 'Email address', type: 'email', maxLength: 255, autoComplete: 'email' },
    { name: 'phone', label: 'Phone number', type: 'tel', maxLength: 40, autoComplete: 'tel' },
    { name: 'unit_count', label: 'Number of units', type: 'number', min: 1, max: 9999 },
];

export default function Contact() {
    const sent = usePage().flash.contactSent === true;
    return (
        <PublicLayout>
            <Head title="Contact Roommah" />
            <div className="grid items-start gap-10 lg:grid-cols-2">
                <div className="flex max-w-xl flex-col gap-3">
                    <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">Talk to Roommah</h1>
                    <p className="text-lg text-muted-foreground">
                        Tell us where you host, how many units you manage, and what you want to get working first.
                    </p>
                </div>
                <Card>
                    <CardContent className="flex flex-col gap-4">
                        {sent && (
                            <p role="status" className="rounded-lg border border-success/30 bg-success/10 p-3 text-sm">
                                Thanks for the enquiry. We’ll reply to the email address you provided.
                            </p>
                        )}
                        <Form action="/contact" method="post" resetOnSuccess className="flex flex-col gap-5">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        {fields.map(({ name, label, ...input }) => (
                                            <div key={name} className="flex flex-col gap-1.5">
                                                <Label htmlFor={name}>{label}</Label>
                                                <Input id={name} name={name} {...input} required />
                                                {errors[name] && (
                                                    <p role="alert" className="text-sm text-destructive-foreground">
                                                        {errors[name]}
                                                    </p>
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                    <div hidden>
                                        <label htmlFor="contact-website">Website</label>
                                        <input id="contact-website" name="website" tabIndex={-1} autoComplete="off" />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="message">How can we help?</Label>
                                        <textarea
                                            id="message"
                                            name="message"
                                            rows={5}
                                            maxLength={2000}
                                            required
                                            className="rounded-lg border bg-background p-3 text-sm focus-visible:ring-2 focus-visible:ring-ring"
                                        />
                                        {errors.message && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors.message}
                                            </p>
                                        )}
                                    </div>
                                    <Button type="submit" className="self-start" loading={processing}>
                                        Send enquiry
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </div>
        </PublicLayout>
    );
}
