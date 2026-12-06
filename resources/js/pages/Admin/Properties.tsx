import { Form, Head, Link } from '@inertiajs/react';

import { PropertyDirectoryFilters, PropertyDirectoryPages } from '@/components/pms/admin/property-directory-filters';
import { AdminBookingControls } from '@/components/pms/booking/admin-booking-controls';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type PropertyRow = {
    id: number;
    code: string;
    name: string;
    city: string | null;
    currency: string;
    status: BadgeData;
    can_invite_owner: boolean;
    go_live_review_url?: string;
    features: Record<string, boolean>;
    booking_mode?: 'api' | 'microsite';
};

type Props = {
    properties: PropertyRow[];
    storeUrl: string;
    filters: { search: string; status: string; type: string; page: number };
    types: { value: string; label: string }[];
    more: boolean;
};

export default function Properties({ properties, storeUrl, filters, types, more }: Props) {
    return (
        <AppLayout title="Properties">
            <Head title="Admin · Properties" />
            <Card>
                <CardHeader>
                    <CardTitle>Create property</CardTitle>
                    <CardDescription>Issues the next sequential RM code and seeds default settings.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={storeUrl} method="post" className="grid gap-4 sm:grid-cols-4 sm:items-end">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5 sm:col-span-2">
                                    <Label htmlFor="prop-name">Property name</Label>
                                    <Input id="prop-name" name="name" required placeholder="Bukit Bintang Suites" />
                                    {errors.name && (
                                        <p className="text-sm text-destructive-foreground">{errors.name}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="prop-country">Country</Label>
                                    <Input id="prop-country" name="country_code" defaultValue="MY" maxLength={2} />
                                </div>
                                <Button type="submit" loading={processing}>
                                    Create property
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardTitle>All properties</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <PropertyDirectoryFilters key={JSON.stringify(filters)} filters={filters} types={types} />
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Code</TableHead>
                                <TableHead>Name</TableHead>
                                <TableHead>Currency</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Online booking</TableHead>
                                <TableHead className="text-right">Action</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {properties.map((p) => (
                                <TableRow key={p.id}>
                                    <TableCell className="font-mono text-xs">{p.code}</TableCell>
                                    <TableCell className="font-medium">
                                        {p.name}
                                        {p.city && <p className="text-sm text-muted-foreground">{p.city}</p>}
                                    </TableCell>
                                    <TableCell>{p.currency}</TableCell>
                                    <TableCell>
                                        <StatusBadge badge={p.status} />
                                    </TableCell>
                                    <TableCell>
                                        <AdminBookingControls
                                            code={p.code}
                                            enabled={p.features['booking-engine']}
                                            mode={p.booking_mode}
                                        />
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            {p.status.value !== 'suspended' && (
                                                <Link
                                                    href={`/admin/properties/${p.code}/support-access`}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    Support access
                                                </Link>
                                            )}
                                            <Link
                                                href={`/admin/properties/${p.code}/features`}
                                                className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                            >
                                                Features
                                            </Link>
                                            <Link
                                                href={`/admin/properties/${p.code}/commissions`}
                                                className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                            >
                                                Commissions
                                            </Link>
                                            {p.go_live_review_url && (
                                                <Link
                                                    href={p.go_live_review_url}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    Review
                                                </Link>
                                            )}
                                            {p.can_invite_owner && (
                                                <Link
                                                    href={`/admin/properties/${p.code}/owner-invitations`}
                                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                >
                                                    Invite owner
                                                </Link>
                                            )}
                                            {p.status.value === 'suspended' ? (
                                                <Form
                                                    action={`/admin/properties/${p.code}/suspensions`}
                                                    method="delete"
                                                >
                                                    {({ processing }) => (
                                                        <Button
                                                            type="submit"
                                                            size="sm"
                                                            variant="outline"
                                                            loading={processing}
                                                        >
                                                            Reactivate
                                                        </Button>
                                                    )}
                                                </Form>
                                            ) : (
                                                <Form action={`/admin/properties/${p.code}/suspensions`} method="post">
                                                    {({ processing }) => (
                                                        <Button
                                                            type="submit"
                                                            size="sm"
                                                            variant="destructive"
                                                            loading={processing}
                                                        >
                                                            Suspend
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))}
                            {properties.length === 0 && (
                                <TableRow>
                                    <TableCell colSpan={6}>No properties match these filters.</TableCell>
                                </TableRow>
                            )}
                        </TableBody>
                    </Table>
                    <PropertyDirectoryPages filters={filters} more={more} />
                </CardContent>
            </Card>
        </AppLayout>
    );
}
