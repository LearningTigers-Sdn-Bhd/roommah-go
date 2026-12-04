import { Head, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

interface GuestRow {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    is_vip: boolean;
    blacklisted_at: string | null;
}

export default function GuestsIndex({ guests }: { guests: GuestRow[] }) {
    return (
        <AppLayout title="Guests">
            <Head title="Guests" />
            <Card>
                <CardHeader>
                    <CardTitle>Guests</CardTitle>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Guest</TableHead>
                                <TableHead>Email</TableHead>
                                <TableHead>Phone</TableHead>
                                <TableHead>Flags</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {guests.map((guest) => (
                                <TableRow key={guest.id}>
                                    <TableCell className="font-medium">
                                        <Link href={`guests/${guest.id}`}>{guest.name}</Link>
                                    </TableCell>
                                    <TableCell>{guest.email ?? '—'}</TableCell>
                                    <TableCell className="tabular-nums">{guest.phone ?? '—'}</TableCell>
                                    <TableCell className="flex gap-1">
                                        {guest.is_vip && <Badge variant="info">VIP</Badge>}
                                        {guest.blacklisted_at && <Badge variant="error">Blacklisted</Badge>}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
