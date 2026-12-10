import { Form, Link, usePage } from '@inertiajs/react';

import { Reveal } from '@/components/public/reveal';
import { editorialHeading, publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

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

export function ContactSection() {
    const sent = usePage().flash.contactSent === true;

    return (
        <section
            id="contact"
            aria-labelledby="contact-title"
            className="brand-paper marketing-home-blue bg-background py-14 text-foreground sm:py-24"
        >
            <Reveal className={cn(publicWidth, 'grid items-start gap-7 lg:grid-cols-[4fr_6fr] lg:gap-14')}>
                <div className="flex max-w-xl flex-col items-start gap-4">
                    <h2 id="contact-title" className={editorialHeading}>
                        Let’s talk hosting.
                    </h2>
                    <p className="max-w-sm leading-relaxed text-muted-foreground">
                        Tell us where you host, how many units you manage, and what you want to get working first.
                    </p>
                    <p className="max-w-sm text-sm text-muted-foreground">
                        Already using Roommah?{' '}
                        <Link href="/login" className="font-medium text-primary underline underline-offset-4">
                            Sign in to your workspace.
                        </Link>
                    </p>
                </div>
                <Card className="rounded-2xl border-border py-5 sm:py-7">
                    <CardContent className="flex flex-col gap-5 px-4 sm:px-7">
                        <h3 className="text-2xl font-semibold tracking-tight">Send an enquiry</h3>
                        {sent && (
                            <p role="status" className="rounded-lg border border-success/30 bg-success/10 p-3 text-sm">
                                Thanks for the enquiry. We’ll reply to the email address you provided.
                            </p>
                        )}
                        <Form
                            action="/contact"
                            method="post"
                            options={{ preserveScroll: true }}
                            resetOnSuccess
                            className="flex flex-col gap-5"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        {fields.map(({ name, label, ...input }) => (
                                            <div key={name} className="flex flex-col gap-1.5">
                                                <Label htmlFor={name}>{label}</Label>
                                                <Input
                                                    id={name}
                                                    name={name}
                                                    {...input}
                                                    required
                                                    className="bg-background!"
                                                    aria-invalid={Boolean(errors[name])}
                                                    aria-describedby={errors[name] ? name + '-error' : undefined}
                                                />
                                                {errors[name] && (
                                                    <p
                                                        id={name + '-error'}
                                                        role="alert"
                                                        className="text-sm text-destructive-foreground"
                                                    >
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
                                            aria-invalid={Boolean(errors.message)}
                                            aria-describedby={errors.message ? 'message-error' : undefined}
                                            rows={5}
                                            maxLength={2000}
                                            required
                                            className="rounded-lg border border-input bg-background p-3 text-sm focus-visible:ring-2 focus-visible:ring-ring"
                                        />
                                        {errors.message && (
                                            <p
                                                id="message-error"
                                                role="alert"
                                                className="text-sm text-destructive-foreground"
                                            >
                                                {errors.message}
                                            </p>
                                        )}
                                    </div>
                                    <Button type="submit" size="xl" className="self-end" loading={processing}>
                                        Send enquiry
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </Reveal>
        </section>
    );
}
