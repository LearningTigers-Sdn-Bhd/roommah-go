import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type Terms = { percent: number; hours: number; days: number };
type Props = { terms: Terms; url: string; cataloguesUrl: string };

export default function AgentPayments({ terms, url, cataloguesUrl }: Props) {
    return (
        <AppLayout
            title="Agent payments"
            actions={
                <Link href={cataloguesUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to catalogues
                </Link>
            }
        >
            <Head title="Agent payments" />
            <Card>
                <CardHeader>
                    <CardTitle>Property payment terms</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form action={url} method="put" className="grid max-w-xl gap-3">
                        {({ errors, processing }) => (
                            <>
                                <Term name="percent" label="Deposit (%)" max={100} value={terms.percent} required />
                                <Term
                                    name="hours"
                                    label="Deposit due within (hours)"
                                    max={8760}
                                    value={terms.hours}
                                    required
                                />
                                <Term
                                    name="days"
                                    label="Full payment (days before arrival)"
                                    max={365}
                                    value={terms.days}
                                    required
                                />
                                {errors.percent && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.percent}
                                    </p>
                                )}
                                <Button className="w-fit" loading={processing}>
                                    Save property terms
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}

function Term({
    label,
    name,
    max,
    value,
    required,
}: {
    label: string;
    name: string;
    max: number;
    value?: number | null;
    required?: boolean;
}) {
    return (
        <label className="grid gap-1.5 text-sm">
            {label}
            <Input
                name={name}
                type="number"
                min="1"
                max={max}
                step="1"
                defaultValue={value ?? ''}
                required={required}
            />
        </label>
    );
}
