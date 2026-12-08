import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export interface BedRow {
    id: number;
    unit_id: number;
    label: string;
    position: number;
    housekeeping_status: string;
    archived_at: string | null;
}

type Props = {
    unit: { id: number; name: string } | null;
    beds: BedRow[];
    defaultPrefix: string;
    bedLimit: number;
    baseUrl: string;
    canManage: boolean;
    onClose: () => void;
};

export function DormBedsDialog({ unit, beds, defaultPrefix, bedLimit, baseUrl, canManage, onClose }: Props) {
    const [mode, setMode] = useState<'generate' | 'manual'>('generate');
    if (!unit) return null;

    const unitBeds = beds.filter((b) => b.unit_id === unit.id);
    const activeBeds = unitBeds.filter((b) => !b.archived_at);
    const archivedBeds = unitBeds.filter((b) => b.archived_at);

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Beds · {unit.name}</DialogTitle>
                </DialogHeader>
                <div className="flex flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <p className="text-sm font-medium">Active beds ({activeBeds.length})</p>
                        {activeBeds.length === 0 ? (
                            <p className="text-sm text-muted-foreground">No active beds yet.</p>
                        ) : (
                            <div className="flex flex-col gap-1.5">
                                {activeBeds.map((bed) => (
                                    <div
                                        key={bed.id}
                                        className="flex items-center justify-between gap-2 rounded-md border px-3 py-1.5"
                                    >
                                        <span className="text-sm font-medium">{bed.label}</span>
                                        <div className="flex items-center gap-2">
                                            <Badge variant="outline" className="capitalize">
                                                {bed.housekeeping_status}
                                            </Badge>
                                            {canManage && (
                                                <Form
                                                    action={`${baseUrl}/units/${unit.id}/beds/${bed.id}/archives`}
                                                    method="post"
                                                >
                                                    {({ processing }) => (
                                                        <Button
                                                            type="submit"
                                                            size="sm"
                                                            variant="ghost"
                                                            loading={processing}
                                                        >
                                                            Archive
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    {canManage && (
                        <div className="flex flex-col gap-3 rounded-md border p-3">
                            <div className="flex items-center gap-2">
                                <Button
                                    type="button"
                                    size="sm"
                                    variant={mode === 'generate' ? 'default' : 'outline'}
                                    onClick={() => setMode('generate')}
                                >
                                    Generate
                                </Button>
                                <Button
                                    type="button"
                                    size="sm"
                                    variant={mode === 'manual' ? 'default' : 'outline'}
                                    onClick={() => setMode('manual')}
                                >
                                    Manual
                                </Button>
                            </div>
                            {mode === 'generate' ? (
                                <Form action={`${baseUrl}/beds/generate`} method="post" className="flex flex-col gap-2">
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="unit_ids[]" value={unit.id} />
                                            <div className="grid grid-cols-2 gap-2">
                                                <div className="flex flex-col gap-1">
                                                    <Label htmlFor="gen_count">Count (1–{bedLimit})</Label>
                                                    <Input
                                                        id="gen_count"
                                                        name="count"
                                                        type="number"
                                                        min={1}
                                                        max={bedLimit}
                                                        defaultValue={4}
                                                    />
                                                </div>
                                                <div className="flex flex-col gap-1">
                                                    <Label htmlFor="gen_prefix">Prefix</Label>
                                                    <Input
                                                        id="gen_prefix"
                                                        name="prefix"
                                                        maxLength={10}
                                                        defaultValue={defaultPrefix}
                                                    />
                                                </div>
                                            </div>
                                            <Button type="submit" size="sm" loading={processing}>
                                                Add beds
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            ) : (
                                <Form
                                    action={`${baseUrl}/units/${unit.id}/beds`}
                                    method="post"
                                    className="flex items-end gap-2"
                                >
                                    {({ processing }) => (
                                        <>
                                            <div className="flex flex-1 flex-col gap-1">
                                                <Label htmlFor="bed_label">Bed label</Label>
                                                <Input
                                                    id="bed_label"
                                                    name="label"
                                                    maxLength={30}
                                                    placeholder="Top bunk A1"
                                                    required
                                                />
                                            </div>
                                            <Button type="submit" size="sm" loading={processing}>
                                                Add bed
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    )}

                    {archivedBeds.length > 0 && (
                        <div className="flex flex-col gap-1.5">
                            <p className="text-xs font-medium text-muted-foreground">
                                Archived beds ({archivedBeds.length})
                            </p>
                            {archivedBeds.map((bed) => (
                                <div
                                    key={bed.id}
                                    className="flex items-center justify-between gap-2 rounded-md border border-dashed px-3 py-1.5"
                                >
                                    <span className="text-sm text-muted-foreground">{bed.label}</span>
                                    {canManage && (
                                        <Form
                                            action={`${baseUrl}/units/${unit.id}/beds/${bed.id}/archives`}
                                            method="delete"
                                        >
                                            {({ processing }) => (
                                                <Button type="submit" size="sm" variant="ghost" loading={processing}>
                                                    Restore
                                                </Button>
                                            )}
                                        </Form>
                                    )}
                                </div>
                            ))}
                        </div>
                    )}
                </div>
                <DialogFooter>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Close
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}
