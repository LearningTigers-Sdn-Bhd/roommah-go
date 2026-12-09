import { Head, Link, router } from '@inertiajs/react';
import { ArrowDown, ArrowUp } from 'lucide-react';

import { ArchiveSetting } from '@/components/pms/archive-setting';
import { FacilityFormDialog } from '@/components/pms/facilities/facility-form-dialog';
import type { FacilityRow, FacilitySettingsShared } from '@/components/pms/facilities/types';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = FacilitySettingsShared & {
    facilities: FacilityRow[];
};

export default function FacilitiesIndex({
    kind,
    basePath,
    bookedByOptions,
    rateBasisOptions,
    currency,
    facilities,
}: Props) {
    const isActivity = kind === 'activity';
    const title = isActivity ? 'Activities' : 'Facilities';
    const activeRows = facilities.filter((f) => f.active);

    function toggleActive(f: FacilityRow) {
        router.put(
            `${basePath}/${f.id}`,
            {
                name: f.name,
                code: f.code,
                booked_by: f.booked_by,
                capacity: f.capacity,
                rate_basis: f.rate_basis,
                charge_by_hand: f.default_amount == null,
                default_amount: f.default_amount,
                private_amount: f.private_amount,
                needs_guide: f.needs_guide,
                needs_boat: f.needs_boat,
                active: !f.active,
            },
            { preserveScroll: true },
        );
    }

    function move(index: number, delta: number) {
        const ids = activeRows.map((f) => f.id);
        const target = index + delta;
        if (target < 0 || target >= ids.length) return;
        [ids[index], ids[target]] = [ids[target], ids[index]];
        router.put(`${basePath}/order`, { ids }, { preserveScroll: true });
    }

    return (
        <AppLayout
            title={title}
            actions={
                <FacilityFormDialog
                    kind={kind}
                    actionUrl={basePath}
                    currency={currency}
                    bookedByOptions={bookedByOptions}
                    rateBasisOptions={rateBasisOptions}
                />
            }
        >
            <Head title={title} />
            {isActivity && (
                <nav aria-label="Activities settings" className="flex flex-wrap gap-2">
                    <Link
                        href={basePath}
                        aria-current="page"
                        className={buttonVariants({ size: 'sm', variant: 'secondary' })}
                    >
                        Activities
                    </Link>
                    <Link href={`${basePath}/guides`} className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                        Guides
                    </Link>
                    <Link href={`${basePath}/boats`} className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                        Boats
                    </Link>
                </nav>
            )}
            <Card>
                <CardHeader>
                    <CardTitle>{title}</CardTitle>
                    <CardDescription>
                        {isActivity
                            ? 'Tours and trips guests join, with their sessions, guides and boats.'
                            : 'Halls, rooms and equipment staff can book.'}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {facilities.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            No {isActivity ? 'activities' : 'facilities'} yet.
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Available</TableHead>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Booked by</TableHead>
                                    <TableHead>How many</TableHead>
                                    <TableHead className="text-right">Rate ({currency})</TableHead>
                                    {isActivity && <TableHead>Sessions</TableHead>}
                                    <TableHead className="text-right">Actions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {facilities.map((f) => {
                                    const activeIdx = activeRows.findIndex((a) => a.id === f.id);
                                    const unit =
                                        f.booked_by === 'person' ? 'people' : f.capacity === 1 ? 'item' : 'items';
                                    return (
                                        <TableRow key={f.id} className={!f.active ? 'opacity-60' : undefined}>
                                            <TableCell>
                                                <input
                                                    type="checkbox"
                                                    aria-label={`Toggle ${f.name} available`}
                                                    checked={f.active}
                                                    onChange={() => toggleActive(f)}
                                                />
                                            </TableCell>
                                            <TableCell className="font-medium">
                                                <Link href={`${basePath}/${f.id}`} className="hover:underline">
                                                    {f.name}
                                                </Link>
                                            </TableCell>
                                            <TableCell>{f.booked_by === 'person' ? 'Person' : 'Item'}</TableCell>
                                            <TableCell className="tabular-nums">
                                                {f.capacity} {unit}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {f.default_amount != null
                                                    ? `${f.default_amount} ${f.rate_label.toLowerCase()}`
                                                    : 'Charge by hand'}
                                            </TableCell>
                                            {isActivity && (
                                                <TableCell>
                                                    {f.session_times.length === 0 ? (
                                                        <span className="text-muted-foreground">Any time</span>
                                                    ) : (
                                                        <div className="flex flex-wrap gap-1">
                                                            {f.session_times.slice(0, 3).map((t) => (
                                                                <Badge
                                                                    key={t}
                                                                    variant="outline"
                                                                    className="tabular-nums"
                                                                >
                                                                    {t}
                                                                </Badge>
                                                            ))}
                                                            {f.session_times.length > 3 && (
                                                                <Badge variant="secondary">
                                                                    +{f.session_times.length - 3}
                                                                </Badge>
                                                            )}
                                                        </div>
                                                    )}
                                                </TableCell>
                                            )}
                                            <TableCell className="text-right">
                                                <div className="inline-flex items-center gap-1">
                                                    {f.active && activeRows.length > 1 && (
                                                        <>
                                                            <Button
                                                                type="button"
                                                                size="icon"
                                                                variant="ghost"
                                                                aria-label={`Move ${f.name} up`}
                                                                disabled={activeIdx <= 0}
                                                                onClick={() => move(activeIdx, -1)}
                                                            >
                                                                <ArrowUp className="size-4" aria-hidden="true" />
                                                            </Button>
                                                            <Button
                                                                type="button"
                                                                size="icon"
                                                                variant="ghost"
                                                                aria-label={`Move ${f.name} down`}
                                                                disabled={activeIdx >= activeRows.length - 1}
                                                                onClick={() => move(activeIdx, 1)}
                                                            >
                                                                <ArrowDown className="size-4" aria-hidden="true" />
                                                            </Button>
                                                        </>
                                                    )}
                                                    <Link
                                                        href={`${basePath}/${f.id}`}
                                                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                                    >
                                                        Edit
                                                    </Link>
                                                    <ArchiveSetting url={`${basePath}/${f.id}`} name={f.name} />
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
