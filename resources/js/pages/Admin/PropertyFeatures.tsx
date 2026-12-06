import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    code: string;
    name: string;
    features: { name: string; label: string; description: string; active: boolean }[];
};

export default function PropertyFeatures({ code, name, features }: Props) {
    return (
        <AppLayout title={`${name} · Features`}>
            <Head title={`${name} · Features`} />
            <Link href="/admin/properties" className="self-start text-sm underline">
                All properties
            </Link>
            <Card>
                <CardContent className="flex flex-col gap-4">
                    {features.map((item) => (
                        <Form
                            key={item.name}
                            action={`/admin/properties/${code}/features/${item.name}`}
                            method="put"
                            transform={() => ({ active: !item.active })}
                            className="flex flex-wrap items-center justify-between gap-2 border-b pb-4 last:border-b-0 last:pb-0"
                        >
                            {({ processing }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <p className="font-medium">
                                            {item.label} · {item.active ? 'On' : 'Off'}
                                        </p>
                                        <p className="text-sm text-muted-foreground">{item.description}</p>
                                    </div>
                                    <Button
                                        variant="outline"
                                        type="submit"
                                        loading={processing}
                                        aria-label={`${item.active ? 'Disable' : 'Enable'} ${item.label}`}
                                    >
                                        {item.active ? 'Disable' : 'Enable'}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ))}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
