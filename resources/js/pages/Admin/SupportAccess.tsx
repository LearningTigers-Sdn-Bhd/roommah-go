import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    property: { code: string; name: string };
    staff: { id: number; name: string; email: string }[];
};

export default function SupportAccess({ property, staff }: Props) {
    const options = staff.map((user) => ({ value: String(user.id), label: `${user.name} · ${user.email}` }));
    return (
        <AppLayout title={`Support access · ${property.name}`}>
            <Head title="Support access" />
            <Link href="/admin/properties" className="self-start text-sm underline">
                All properties
            </Link>
            <Card className="max-w-xl">
                <CardContent>
                    {options.length === 0 ? (
                        <p>No eligible staff accounts.</p>
                    ) : (
                        <Form
                            action={`/admin/properties/${property.code}/support-access`}
                            method="post"
                            className="flex flex-col gap-4"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <p className="text-sm text-muted-foreground">
                                        Access lasts 30 minutes. The owner receives a summary after the session.
                                    </p>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="support-staff">Staff account</Label>
                                        <Select items={options} name="staff_id" defaultValue={options[0].value}>
                                            <SelectTrigger id="support-staff">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {options.map((option) => (
                                                    <SelectItem key={option.value} value={option.value}>
                                                        {option.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.staff_id && (
                                            <p className="text-sm text-destructive-foreground">{errors.staff_id}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="support-reason">Reason</Label>
                                        <Input id="support-reason" name="reason" required maxLength={240} />
                                        {errors.reason && (
                                            <p className="text-sm text-destructive-foreground">{errors.reason}</p>
                                        )}
                                    </div>
                                    <Button type="submit" loading={processing} className="self-start">
                                        Start support access
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
