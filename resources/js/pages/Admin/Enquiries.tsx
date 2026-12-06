import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    enquiries: {
        id: number;
        property_name: string;
        name: string;
        email: string;
        location: string;
        status: string;
        created_at: string;
        unit_count: number;
    }[];
    status: string;
    search: string;
    page: number;
    more: boolean;
};

export default function Enquiries({ enquiries, status, search, page, more }: Props) {
    const href = (nextStatus: string, nextPage = 1) =>
        `/admin/enquiries?${new URLSearchParams({ status: nextStatus, search, page: String(nextPage) })}`;
    return (
        <AppLayout title="Enquiries">
            <Head title="Contact enquiries" />
            <nav aria-label="Enquiry status" className="flex flex-wrap gap-4 text-sm">
                {['', 'new', 'contacted', 'closed'].map((option) => (
                    <Link
                        key={option}
                        href={href(option)}
                        aria-current={option === status ? 'page' : undefined}
                        className={`capitalize ${option === status ? 'font-semibold underline' : ''}`}
                    >
                        {option || 'All'}
                    </Link>
                ))}
            </nav>
            <Form action="/admin/enquiries" method="get" className="flex items-end gap-2">
                <input type="hidden" name="status" value={status} />
                <div className="flex flex-col gap-1.5">
                    <Label htmlFor="find-enquiry">Search enquiries</Label>
                    <Input id="find-enquiry" name="search" defaultValue={search} />
                </div>
                <Button type="submit" variant="outline">
                    Search
                </Button>
            </Form>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Property</TableHead>
                        <TableHead>Contact</TableHead>
                        <TableHead>Units</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Received</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {enquiries.map((row) => (
                        <TableRow key={row.id}>
                            <TableCell>
                                <Link href={`/admin/enquiries/${row.id}`} className="font-medium underline">
                                    {row.property_name}
                                </Link>
                                <p className="text-muted-foreground">{row.location}</p>
                            </TableCell>
                            <TableCell>
                                {row.name}
                                <p className="text-muted-foreground">{row.email}</p>
                            </TableCell>
                            <TableCell className="tabular-nums">{row.unit_count}</TableCell>
                            <TableCell className="capitalize">{row.status}</TableCell>
                            <TableCell className="tabular-nums">
                                {new Date(row.created_at).toLocaleDateString('en-MY', {
                                    timeZone: 'Asia/Kuala_Lumpur',
                                })}
                            </TableCell>
                        </TableRow>
                    ))}
                    {enquiries.length === 0 && (
                        <TableRow>
                            <TableCell colSpan={5}>No enquiries match these filters.</TableCell>
                        </TableRow>
                    )}
                </TableBody>
            </Table>
            <div className="flex gap-4 text-sm">
                {page > 1 && (
                    <Link href={href(status, page - 1)} className="underline">
                        Previous
                    </Link>
                )}
                {more && (
                    <Link href={href(status, page + 1)} className="underline">
                        Next
                    </Link>
                )}
            </div>
        </AppLayout>
    );
}
