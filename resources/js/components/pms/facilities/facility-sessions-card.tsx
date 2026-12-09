import { router, useForm } from '@inertiajs/react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { type FormEvent, useMemo, useState } from 'react';

import { Button } from '@/components/ui/button';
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
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { EnumOption } from '@/types/pms';
import type { FacilitySession } from './types';

type Props = {
    facilityName: string;
    sessionsUrl: string;
    sessions: FacilitySession[];
    lengths: EnumOption[];
};

function previewSlots(from: string, to: string, length: number): string[] {
    const parse = (s: string) => {
        const [h, m] = s.split(':').map(Number);
        return Number.isFinite(h) && Number.isFinite(m) ? h * 60 + m : -1;
    };
    const start = parse(from);
    const end = parse(to);
    if (start < 0 || end <= start) return [];
    const step = length === 0 ? end - start : length;
    const fmt = (mins: number) =>
        `${String(Math.floor(mins / 60)).padStart(2, '0')}:${String(mins % 60).padStart(2, '0')}`;
    const out: string[] = [];
    for (let t = start; step > 0 && t + step <= end; t += step) {
        out.push(`${fmt(t)}–${fmt(t + step)}`);
    }
    return out;
}

export function FacilitySessionsCard({ facilityName, sessionsUrl, sessions, lengths }: Props) {
    const [open, setOpen] = useState(false);
    const [editing, setEditing] = useState<FacilitySession | null>(null);
    const form = useForm({ starts_at: '08:00', ends_at: '10:00', length: 0 });
    const errors = form.errors as Record<string, string | undefined>;
    const preview = useMemo(
        () => (editing ? [] : previewSlots(form.data.starts_at, form.data.ends_at, form.data.length)),
        [editing, form.data.starts_at, form.data.ends_at, form.data.length],
    );

    function openAdd() {
        setEditing(null);
        form.setData({ starts_at: '08:00', ends_at: '10:00', length: 0 });
        form.clearErrors();
        setOpen(true);
    }

    function openEdit(s: FacilitySession) {
        setEditing(s);
        form.setData({ starts_at: s.starts_at, ends_at: s.ends_at, length: 0 });
        form.clearErrors();
        setOpen(true);
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        const opts = { preserveScroll: true, onSuccess: () => setOpen(false) };
        if (editing) {
            form.put(`${sessionsUrl}/${editing.id}`, opts);
        } else {
            form.post(sessionsUrl, opts);
        }
    }

    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                <div>
                    <CardTitle>Sessions ({sessions.length})</CardTitle>
                    <CardDescription>
                        Fixed times staff pick when booking {facilityName}. Leave empty to accept any time.
                    </CardDescription>
                </div>
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger render={<Button size="sm" variant="outline" onClick={openAdd} />}>
                        <Plus className="size-4" aria-hidden="true" />
                        Add sessions
                    </DialogTrigger>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>{editing ? 'Edit session' : 'Add sessions'}</DialogTitle>
                        </DialogHeader>
                        <form onSubmit={submit} className="flex flex-col">
                            <DialogPanel className="flex flex-col gap-4">
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="sess-from">From (HH:MM)</Label>
                                        <Input
                                            id="sess-from"
                                            value={form.data.starts_at}
                                            onChange={(e) => form.setData('starts_at', e.target.value)}
                                            placeholder="08:00"
                                            required
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="sess-to">To (HH:MM)</Label>
                                        <Input
                                            id="sess-to"
                                            value={form.data.ends_at}
                                            onChange={(e) => form.setData('ends_at', e.target.value)}
                                            placeholder="22:00"
                                            required
                                        />
                                    </div>
                                </div>
                                {!editing && (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="sess-len">Each lasts</Label>
                                        <Select
                                            name="length"
                                            items={lengths}
                                            value={String(form.data.length)}
                                            onValueChange={(v) => v != null && form.setData('length', Number(v))}
                                        >
                                            <SelectTrigger id="sess-len">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {lengths.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {preview.length > 0 && (
                                            <p className="text-xs text-muted-foreground tabular-nums">
                                                Adds {preview.length}: {preview.slice(0, 6).join(', ')}
                                                {preview.length > 6 ? ` +${preview.length - 6} more` : ''}
                                            </p>
                                        )}
                                    </div>
                                )}
                                {(errors.facility || errors.starts_at || errors.ends_at) && (
                                    <p role="alert" className="text-xs text-destructive">
                                        {errors.facility ?? errors.starts_at ?? errors.ends_at}
                                    </p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
                                <Button type="submit" loading={form.processing}>
                                    {editing
                                        ? 'Save session'
                                        : `Add ${preview.length || 1} session${preview.length === 1 ? '' : 's'}`}
                                </Button>
                            </DialogFooter>
                        </form>
                    </DialogPopup>
                </Dialog>
            </CardHeader>
            <CardContent>
                {sessions.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No fixed sessions. Staff can book any time range.</p>
                ) : (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>From</TableHead>
                                <TableHead>To</TableHead>
                                <TableHead className="text-right">Actions</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {sessions.map((s) => (
                                <TableRow key={s.id}>
                                    <TableCell className="tabular-nums">{s.starts_at}</TableCell>
                                    <TableCell className="tabular-nums">{s.ends_at}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="inline-flex items-center gap-1">
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="ghost"
                                                aria-label={`Edit ${s.starts_at}–${s.ends_at}`}
                                                onClick={() => openEdit(s)}
                                            >
                                                <Pencil className="size-4" aria-hidden="true" />
                                            </Button>
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="ghost"
                                                aria-label={`Delete ${s.starts_at}–${s.ends_at}`}
                                                onClick={() =>
                                                    router.delete(`${sessionsUrl}/${s.id}`, { preserveScroll: true })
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
    );
}
