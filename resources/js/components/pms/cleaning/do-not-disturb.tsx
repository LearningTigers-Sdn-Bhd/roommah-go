import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

export type CleaningUnitOption = { id: number; name: string; doNotDisturb: boolean };

export function DoNotDisturb({
    units,
    baseUrl,
    businessDate,
    canUpdate,
}: {
    units: CleaningUnitOption[];
    baseUrl: string;
    businessDate: string;
    canUpdate: boolean;
}) {
    const [open, setOpen] = useState(false);
    const [unitId, setUnitId] = useState<string | null>(null);
    const selected = units.find((unit) => String(unit.id) === unitId) ?? units[0];
    const items = units.map((unit) => ({
        value: String(unit.id),
        label: unit.doNotDisturb ? `${unit.name} (Do not disturb)` : unit.name,
    }));
    const flagged = units.filter((unit) => unit.doNotDisturb);

    if (!selected || (!canUpdate && flagged.length === 0)) return null;

    return (
        <div className="flex flex-wrap items-center gap-2">
            {canUpdate && (
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger render={<Button variant="outline" size="sm" />}>Do not disturb</DialogTrigger>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Do not disturb</DialogTitle>
                            <DialogDescription>The flag applies to business date {businessDate}.</DialogDescription>
                        </DialogHeader>
                        <Form
                            action={`${baseUrl}/cleaning/units/${selected.id}/do-not-disturb`}
                            method={selected.doNotDisturb ? 'delete' : 'post'}
                            onSuccess={() => setOpen(false)}
                            className="flex flex-col gap-4"
                        >
                            {({ processing }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="do-not-disturb-unit">Unit</Label>
                                        <Select items={items} value={String(selected.id)} onValueChange={setUnitId}>
                                            <SelectTrigger id="do-not-disturb-unit">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectContent>
                                                {items.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectContent>
                                        </Select>
                                    </div>
                                    <DialogFooter>
                                        <Button type="submit" loading={processing}>
                                            {selected.doNotDisturb ? 'Clear flag' : 'Set Do not disturb'}
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogContent>
                </Dialog>
            )}
            {flagged.map((unit) => (
                <Badge key={unit.id} variant="outline">
                    {unit.name} · Do not disturb
                </Badge>
            ))}
        </div>
    );
}
