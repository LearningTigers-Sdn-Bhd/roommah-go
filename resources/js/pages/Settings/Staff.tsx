import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type MemberRow = {
    userId: number;
    name: string;
    email: string;
    roleName: string;
    active: boolean;
};

type InvitationRow = {
    id: number;
    email: string;
    expires_at: string;
    role?: { name: string };
};

type RoleOption = {
    id: number;
    name: string;
};

type Props = {
    members: MemberRow[];
    invitations: InvitationRow[];
    roles: RoleOption[];
    inviteUrl: string;
    bulkUrl: string;
    canManage: boolean;
};

export default function Staff({ members, invitations, roles, inviteUrl, bulkUrl, canManage }: Props) {
    const [roleId, setRoleId] = useState(roles[0] ? String(roles[0].id) : '');
    const roleItems = roles.map((r) => ({ label: r.name, value: String(r.id) }));

    return (
        <AppLayout title="Team & roles">
            <Head title="Team & roles" />
            {canManage && (
                <div>
                    <Link href={bulkUrl} className={buttonVariants({ variant: 'outline' })}>
                        Bulk add staff
                    </Link>
                </div>
            )}
            {canManage && (
                <Card>
                    <CardHeader>
                        <CardTitle>Invite staff member</CardTitle>
                        <CardDescription>
                            Send a 7-day invitation link with a role scoped to this property.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Form action={inviteUrl} method="post" className="grid gap-4 sm:grid-cols-4 sm:items-end">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5 sm:col-span-2">
                                        <Label htmlFor="invite-email">Email</Label>
                                        <Input
                                            id="invite-email"
                                            name="email"
                                            type="email"
                                            required
                                            placeholder="manager@roommah.test"
                                        />
                                        {errors.email && (
                                            <p className="text-sm text-destructive-foreground">{errors.email}</p>
                                        )}
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Role</Label>
                                        <Select
                                            name="role_id"
                                            items={roleItems}
                                            value={roleId}
                                            onValueChange={(v) => setRoleId(v ?? '')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue placeholder="Choose role" />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {roleItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {errors.role_id && (
                                            <p className="text-sm text-destructive-foreground">{errors.role_id}</p>
                                        )}
                                    </div>
                                    <Button type="submit" loading={processing}>
                                        Send invite
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            )}
            <Card>
                <CardHeader>
                    <CardTitle>Staff members</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Name</TableHead>
                                <TableHead>Email</TableHead>
                                <TableHead>Role</TableHead>
                                <TableHead>Status</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {members.map((m) => (
                                <TableRow key={m.userId}>
                                    <TableCell className="font-medium">{m.name}</TableCell>
                                    <TableCell>{m.email}</TableCell>
                                    <TableCell>{m.roleName}</TableCell>
                                    <TableCell>
                                        <Badge variant={m.active ? 'success' : 'secondary'}>
                                            {m.active ? 'Active' : 'Deactivated'}
                                        </Badge>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
            {invitations.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Open invitations</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Email</TableHead>
                                    <TableHead>Role</TableHead>
                                    <TableHead>Expires</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {invitations.map((inv) => (
                                    <TableRow key={inv.id}>
                                        <TableCell className="font-medium">{inv.email}</TableCell>
                                        <TableCell>{inv.role?.name ?? '—'}</TableCell>
                                        <TableCell className="tabular-nums">{inv.expires_at}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            )}
        </AppLayout>
    );
}
