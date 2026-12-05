import { Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData, EnumOption } from '@/types/pms';

type Row = {
    code: string;
    name: string;
    stage: BadgeData;
    step: string;
    progress: number;
    last_activity: string;
    time_zone: string;
    review_url?: string;
};

type Props = {
    rows: Row[];
    stages: EnumOption[];
    stage: string;
    previousUrl: string;
    nextUrl: string;
};

export default function Onboarding({ rows, stages, stage, previousUrl, nextUrl }: Props) {
    return (
        <AppLayout title="Property onboarding">
            <Head title="Property onboarding" />
            <nav aria-label="Onboarding stages" className="flex flex-wrap gap-2">
                {stages.map((option) => (
                    <Link
                        key={option.value}
                        href={option.value ? `/admin/onboarding?stage=${option.value}` : '/admin/onboarding'}
                        aria-current={option.value === stage ? 'page' : undefined}
                        className={buttonVariants({
                            variant: option.value === stage ? 'secondary' : 'ghost',
                            size: 'sm',
                        })}
                    >
                        {option.label}
                    </Link>
                ))}
            </nav>
            <Card>
                <CardContent>
                    {rows.length === 0 ? (
                        <p className="py-8 text-center text-sm text-muted-foreground">No properties at this stage.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Property</TableHead>
                                    <TableHead>Stage</TableHead>
                                    <TableHead>Current step</TableHead>
                                    <TableHead>Progress</TableHead>
                                    <TableHead>Last activity</TableHead>
                                    <TableHead>
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((row) => (
                                    <TableRow key={row.code}>
                                        <TableCell>
                                            <p className="font-medium">{row.name}</p>
                                            <p className="font-mono text-xs text-muted-foreground">{row.code}</p>
                                        </TableCell>
                                        <TableCell>
                                            <StatusBadge badge={row.stage} />
                                        </TableCell>
                                        <TableCell>{row.step}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {row.stage.value === 'suspended' ? '–' : `${row.progress}%`}
                                        </TableCell>
                                        <TableCell className="tabular-nums">
                                            <time dateTime={row.last_activity}>
                                                {new Date(row.last_activity).toLocaleDateString(undefined, {
                                                    timeZone: row.time_zone,
                                                })}
                                            </time>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {row.review_url && (
                                                <Link
                                                    href={row.review_url}
                                                    className={buttonVariants({ variant: 'outline', size: 'sm' })}
                                                >
                                                    Review
                                                </Link>
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
            {(previousUrl || nextUrl) && (
                <nav aria-label="Onboarding pages" className="flex justify-end gap-2">
                    {previousUrl && (
                        <Link href={previousUrl} className={buttonVariants({ variant: 'outline' })}>
                            Previous
                        </Link>
                    )}
                    {nextUrl && (
                        <Link href={nextUrl} className={buttonVariants({ variant: 'outline' })}>
                            Next
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
