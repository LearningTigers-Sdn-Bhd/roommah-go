import { Head, Link } from '@inertiajs/react';

import type { Choice } from '@/components/pms/guest-requests/fields';
import { NewRequest, RequestActionDialog } from '@/components/pms/guest-requests/request-dialogs';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Row = {
    id: number;
    type: string;
    source: string;
    details: string;
    status: 'open' | 'in_progress' | 'resolved' | 'cancelled';
    statusLabel: string;
    assignedTo: number | null;
    assignee: string | null;
    unit: string | null;
    reservation: string | null;
    opened: string;
    resolved: string | null;
    resolutionNote: string | null;
};

type Props = {
    rows: Row[];
    status: string;
    focus: number;
    page: number;
    more: boolean;
    canManage: boolean;
    canResolve: boolean;
    url: string;
    typeOptions: Choice[];
    sourceOptions: Choice[];
    units?: Choice[];
    stays?: Choice[];
    assignees?: Choice[];
};

function allowed(row: Row, manage: boolean, resolve: boolean) {
    const active = row.status === 'open' || row.status === 'in_progress';
    const actions: ('assign' | 'start' | 'resolve' | 'cancel' | 'reopen')[] = [];
    if (manage && active) actions.push('assign');
    if (resolve && row.status === 'open') actions.push('start');
    if (resolve && active) actions.push('resolve');
    if (manage && active) actions.push('cancel');
    if (manage && row.status !== 'open') actions.push('reopen');
    return actions;
}

export default function GuestRequests({
    rows,
    url,
    status,
    focus,
    page,
    more,
    canManage,
    canResolve,
    typeOptions,
    sourceOptions,
    units = [],
    stays = [],
    assignees = [],
}: Props) {
    return (
        <AppLayout
            title="Guest requests"
            actions={
                canManage && (
                    <NewRequest url={url} types={typeOptions} sources={sourceOptions} units={units} stays={stays} />
                )
            }
        >
            <Head title="Guest requests" />
            <nav aria-label="Request status" className="flex flex-wrap gap-2">
                {['active', 'resolved', 'cancelled', 'all'].map((filter) => (
                    <Link
                        key={filter}
                        href={`${url}?status=${filter}`}
                        className={buttonVariants({
                            size: 'sm',
                            variant: filter === status && !focus ? 'secondary' : 'ghost',
                            className: 'capitalize',
                        })}
                    >
                        {filter}
                    </Link>
                ))}
            </nav>
            <Table>
                <TableHeader>
                    <TableRow>
                        {['Request', 'Unit / stay', 'Status', 'Assignee', 'Opened', 'Actions'].map((heading) => (
                            <TableHead key={heading} scope="col">
                                {heading}
                            </TableHead>
                        ))}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rows.map((row) => {
                        const actions = allowed(row, canManage, canResolve);
                        return (
                            <TableRow key={row.id}>
                                <TableCell className="whitespace-normal">
                                    <p className="font-medium">
                                        {typeOptions.find((item) => item.value === row.type)?.label}
                                    </p>
                                    <p className="whitespace-pre-wrap">{row.details}</p>
                                    {row.resolutionNote && (
                                        <p className="text-muted-foreground">{row.resolutionNote}</p>
                                    )}
                                </TableCell>
                                <TableCell>
                                    <p>{row.unit || '—'}</p>
                                    <p className="font-mono">{row.reservation}</p>
                                </TableCell>
                                <TableCell>
                                    <Badge variant="outline">{row.statusLabel}</Badge>
                                </TableCell>
                                <TableCell>{row.assignee || 'Unassigned'}</TableCell>
                                <TableCell className="tabular-nums">{row.opened}</TableCell>
                                <TableCell>
                                    {actions.length > 0 && (
                                        <RequestActionDialog
                                            url={`${url}/${row.id}`}
                                            actions={actions}
                                            staff={assignees}
                                            assigned={row.assignedTo}
                                        />
                                    )}
                                </TableCell>
                            </TableRow>
                        );
                    })}
                    {rows.length === 0 && (
                        <TableRow>
                            <TableCell colSpan={6}>No matching requests.</TableCell>
                        </TableRow>
                    )}
                </TableBody>
            </Table>
            {!focus && (page > 1 || more) && (
                <nav aria-label="Request pages" className="flex gap-2">
                    {page > 1 && (
                        <Link
                            href={`${url}?status=${status}&page=${page - 1}`}
                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                        >
                            Previous
                        </Link>
                    )}
                    {more && (
                        <Link
                            href={`${url}?status=${status}&page=${page + 1}`}
                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                        >
                            Next
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
