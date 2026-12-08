import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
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
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type Option = { id: number; name: string };
type PickerProps = { field: string; label: string; options: Option[]; selected?: Option | null; error?: string };

export function StayClassificationPicker({ field, label, options, selected, error }: PickerProps) {
    const available =
        selected && !options.some((option) => option.id === selected.id) ? [selected, ...options] : options;
    const items = [
        { value: '', label: 'None' },
        ...available.map((option) => ({ value: String(option.id), label: option.name })),
    ];
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={field}>{label}</Label>
            <Select name={field} defaultValue={selected ? String(selected.id) : ''} items={items}>
                <SelectTrigger id={field}>
                    <SelectValue />
                </SelectTrigger>
                <SelectPopup>
                    {items.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
        </div>
    );
}

export function StayClassification({
    field,
    label,
    options,
    selected,
    url,
}: Omit<PickerProps, 'error'> & { url?: string }) {
    const [open, setOpen] = useState(false);
    return (
        <div className="flex flex-wrap items-center gap-2 text-sm">
            <span className="text-muted-foreground">{label}</span>
            <span>{selected?.name ?? 'None'}</span>
            {url && (selected || options.length > 0) && (
                <Dialog open={open} onOpenChange={setOpen}>
                    <DialogTrigger
                        render={<Button size="xs" variant="ghost" />}
                        aria-label={`Change ${label.toLowerCase()}`}
                    >
                        Change
                    </DialogTrigger>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>Change {label.toLowerCase()}</DialogTitle>
                        </DialogHeader>
                        <Form
                            action={url}
                            method="put"
                            onSuccess={() => setOpen(false)}
                            transform={(data) => ({ [field]: Number(data[field]) || null })}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <DialogPanel>
                                        <StayClassificationPicker
                                            field={field}
                                            label={label}
                                            selected={selected}
                                            options={options}
                                            error={errors[field]}
                                        />
                                    </DialogPanel>
                                    <DialogFooter>
                                        <Button variant="outline" onClick={() => setOpen(false)}>
                                            Cancel
                                        </Button>
                                        <Button
                                            type="submit"
                                            loading={processing}
                                            disabled={processing}
                                            render={<BaseButton focusableWhenDisabled />}
                                        >
                                            Save
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogPopup>
                </Dialog>
            )}
        </div>
    );
}

export function BookingClassifications({
    marketSegments,
    salesPeople,
    errors,
}: {
    marketSegments: { id: number; name: string }[];
    salesPeople: { id: number; name: string }[];
    errors: Record<string, string>;
}) {
    return (
        <>
            {marketSegments.length > 0 && (
                <StayClassificationPicker
                    field="market_segment_id"
                    label="Market segment"
                    options={marketSegments}
                    error={errors.market_segment_id}
                />
            )}
            {salesPeople.length > 0 && (
                <StayClassificationPicker
                    field="sales_person_id"
                    label="Sales person"
                    options={salesPeople}
                    error={errors.sales_person_id}
                />
            )}
        </>
    );
}
