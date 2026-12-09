import { useForm } from '@inertiajs/react';
import { ArrowDown, ArrowUp, Columns3 } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import type { EnumOption } from '@/types/pms';

export type CleaningLayout = { columns: string[]; landscape: boolean };

export function CleaningColumns({
    url,
    columns,
    layout,
}: {
    url: string;
    columns: EnumOption[];
    layout: CleaningLayout;
}) {
    const [open, setOpen] = useState(false);
    const form = useForm<CleaningLayout>(layout);
    const orderedColumns = [
        ...form.data.columns.map((key) => columns.find((col) => col.value === key)).filter((col) => col !== undefined),
        ...columns.filter((col) => !form.data.columns.includes(col.value)),
    ];

    function toggle(key: string, visible: boolean) {
        form.setData('columns', visible ? [...form.data.columns, key] : form.data.columns.filter((col) => col !== key));
    }

    function move(index: number, offset: number) {
        const next = [...form.data.columns];
        [next[index], next[index + offset]] = [next[index + offset], next[index]];
        form.setData('columns', next);
    }

    return (
        <Dialog
            open={open}
            onOpenChange={(next) => {
                if (next) {
                    form.setData(layout);
                    form.clearErrors();
                }
                setOpen(next);
            }}
        >
            <DialogTrigger render={<Button size="sm" variant="outline" />}>
                <Columns3 className="size-4" /> Columns
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Cleaning board columns</DialogTitle>
                </DialogHeader>
                <DialogPanel className="flex flex-col gap-3">
                    {orderedColumns.map((column, index) => {
                        const visible = form.data.columns.includes(column.value);
                        return (
                            <div key={column.value} className="flex items-center justify-between gap-2">
                                <Label className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={visible}
                                        disabled={column.value === 'unit' || column.value === 'status'}
                                        onChange={(e) => toggle(column.value, e.target.checked)}
                                    />
                                    {column.label}
                                </Label>
                                {visible && (
                                    <div className="flex gap-1">
                                        <Button
                                            size="icon-sm"
                                            variant="ghost"
                                            aria-label={`Move ${column.label} up`}
                                            disabled={index === 0}
                                            onClick={() => move(index, -1)}
                                        >
                                            <ArrowUp />
                                        </Button>
                                        <Button
                                            size="icon-sm"
                                            variant="ghost"
                                            aria-label={`Move ${column.label} down`}
                                            disabled={index >= form.data.columns.length - 1}
                                            onClick={() => move(index, 1)}
                                        >
                                            <ArrowDown />
                                        </Button>
                                    </div>
                                )}
                            </div>
                        );
                    })}
                    <Label className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={form.data.landscape}
                            onChange={(e) => form.setData('landscape', e.target.checked)}
                        />
                        Print in landscape
                    </Label>
                    {form.errors.columns && (
                        <p className="text-sm text-destructive" role="alert">
                            {form.errors.columns}
                        </p>
                    )}
                </DialogPanel>
                <DialogFooter>
                    <Button
                        variant="outline"
                        onClick={() => form.setData({ columns: columns.map((col) => col.value), landscape: true })}
                    >
                        Reset draft
                    </Button>
                    <Button
                        loading={form.processing}
                        onClick={() => form.put(url, { preserveScroll: true, onSuccess: () => setOpen(false) })}
                    >
                        Save layout
                    </Button>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
