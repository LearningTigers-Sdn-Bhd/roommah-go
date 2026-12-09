import { Head, Link, router, useForm } from '@inertiajs/react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type CrewRow = {
    id: number;
    name: string;
    phone?: string | null;
    seats?: number | null;
    active: boolean;
    upcoming_sessions: number;
};

type Props = {
    tab: 'guides' | 'boats';
    rows: CrewRow[];
    basePath: string;
    activitiesPath: string;
};

export default function FacilityCrewSettings({ tab, rows, basePath, activitiesPath }: Props) {
    const isBoats = tab === 'boats';
    const label = isBoats ? 'Boats' : 'Guides';
    const singular = isBoats ? 'boat' : 'guide';
    const [open, setOpen] = useState(false);
    const [editing, setEditing] = useState<CrewRow | null>(null);
    const form = useForm({ name: '', phone: '', seats: '', active: true });
    const errors = form.errors as Record<string, string | undefined>;

    function openAdd() {
        setEditing(null);
        form.setData({ name: '', phone: '', seats: '', active: true });
        form.clearErrors();
        setOpen(true);
    }

    function openEdit(r: CrewRow) {
        setEditing(r);
        form.setData({
            name: r.name,
            phone: r.phone ?? '',
            seats: r.seats != null ? String(r.seats) : '',
            active: r.active,
        });
        form.clearErrors();
        setOpen(true);
    }

    function toggleActive(r: CrewRow) {
        router.put(
            `${basePath}/${r.id}`,
            {
                name: r.name,
                ...(isBoats ? { seats: r.seats } : { phone: r.phone }),
                active: !r.active,
            },
            { preserveScroll: true },
        );
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            name: d.name,
            ...(isBoats
                ? { seats: d.seats === '' ? null : Number(d.seats) }
                : { phone: d.phone === '' ? null : d.phone }),
            active: d.active,
        }));
        const opts = { preserveScroll: true, onSuccess: () => setOpen(false) };
        if (editing) form.put(`${basePath}/${editing.id}`, opts);
        else form.post(basePath, opts);
    }

    return (
        <AppLayout
            title={`Activities · ${label}`}
            actions={
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger render={<Button size="sm" onClick={openAdd} />}>
                        <Plus className="size-4" aria-hidden="true" />
                        Add {singular}
                    </DialogTrigger>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>
                                {editing ? `Edit ${singular}` : `Add ${singular}`}
                            </DialogTitle>
                        </DialogHeader>
                        <form onSubmit={submit} className="flex flex-col">
                            <DialogPanel className="flex flex-col gap-3">
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="crew-name">Name</Label>
                                    <Input
                                        id="crew-name"
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                        required
                                    />
                                    {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
                                </div>
                                {isBoats ? (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="crew-seats">Guest seats (optional)</Label>
                                        <Input
                                            id="crew-seats"
                                            type="number"
                                            min={1}
                                            max={999}
                                            value={form.data.seats}
                                            onChange={(e) => form.setData('seats', e.target.value)}
                                        />
                                    </div>
                                ) : (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="crew-phone">Phone (optional)</Label>
                                        <Input
                                            id="crew-phone"
                                            value={form.data.phone}
                                            onChange={(e) => form.setData('phone', e.target.value)}
                                        />
                                    </div>
                                )}
                                <Label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        checked={form.data.active}
                                        onChange={(e) => form.setData('active', e.target.checked)}
                                    />
                                    Available
                                </Label>
                                {errors.facility && (
                                    <p role="alert" className="text-xs text-destructive">
                                        {errors.facility}
                                    </p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={form.processing}>
                                    Save
                                </Button>
                            </DialogFooter>
                        </form>
                    </DialogPopup>
                </Dialog>
            }
        >
            <Head title={`Activities · ${label}`} />
            <nav aria-label="Activities settings" className="flex flex-wrap gap-2">
                <Link href={activitiesPath} className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                    Activities
                </Link>
                <Link
                    href={`${activitiesPath}/guides`}
                    aria-current={!isBoats ? 'page' : undefined}
                    className={buttonVariants({ size: 'sm', variant: !isBoats ? 'secondary' : 'ghost' })}
                >
                    Guides
                </Link>
                <Link
                    href={`${activitiesPath}/boats`}
                    aria-current={isBoats ? 'page' : undefined}
                    className={buttonVariants({ size: 'sm', variant: isBoats ? 'secondary' : 'ghost' })}
                >
                    Boats
                </Link>
            </nav>
            <Card>
                <CardHeader>
                    <CardTitle>{label}</CardTitle>
                    <CardDescription>
                        {isBoats
                            ? 'Boats assigned to activity sessions. Guest seats warn when bookings exceed them.'
                            : 'Guides assigned to activity sessions.'}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {rows.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No {label.toLowerCase()} yet.</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Available</TableHead>
                                    <TableHead>Name</TableHead>
                                    <TableHead>{isBoats ? 'Seats' : 'Phone'}</TableHead>
                                    <TableHead className="text-right">Upcoming sessions</TableHead>
                                    <TableHead className="text-right">Actions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((r) => (
                                    <TableRow key={r.id} className={!r.active ? 'opacity-60' : undefined}>
                                        <TableCell>
                                            <input
                                                type="checkbox"
                                                aria-label={`Toggle ${r.name} available`}
                                                checked={r.active}
                                                onChange={() => toggleActive(r)}
                                            />
                                        </TableCell>
                                        <TableCell className="font-medium">{r.name}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {isBoats ? (r.seats ?? '—') : (r.phone || '—')}
                                        </TableCell>
                                        <TableCell className="text-right tabular-nums">{r.upcoming_sessions}</TableCell>
                                        <TableCell className="text-right">
                                            <div className="inline-flex items-center gap-1">
                                                <Button
                                                    type="button"
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Edit ${r.name}`}
                                                    onClick={() => openEdit(r)}
                                                >
                                                    <Pencil className="size-4" aria-hidden="true" />
                                                </Button>
                                                <Button
                                                    type="button"
                                                    size="icon"
                                                    variant="ghost"
                                                    aria-label={`Delete ${r.name}`}
                                                    disabled={r.upcoming_sessions > 0}
                                                    title={
                                                        r.upcoming_sessions > 0
                                                            ? 'Picked for upcoming sessions. Pick someone else first.'
                                                            : `Delete ${r.name}`
                                                    }
                                                    onClick={() =>
                                                        router.delete(`${basePath}/${r.id}`, { preserveScroll: true })
                                                    }
                                                >
                                                    <Trash2 className="size-4" aria-hidden="true" />
                                                </Button>
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
