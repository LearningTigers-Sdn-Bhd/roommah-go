import { useId, type ComponentProps } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { Named, Option } from '@/types/transport';

type Choice = Option & { disabled?: boolean };

export function selectOptions(rows: Named[], current?: number | null): Choice[] {
    return rows
        .filter((row) => row.active || row.id === current)
        .map((row) => ({ value: String(row.id), label: row.name }));
}

export function TransportSelect({
    label,
    name,
    items,
    value,
    change,
    empty,
    disabled,
}: {
    label: string;
    name: string;
    items: Choice[];
    value: string | number | null;
    change: (value: string | null) => void;
    empty?: string;
    disabled?: boolean;
}) {
    const id = useId();
    const options = empty ? [{ value: '', label: empty }, ...items] : items;
    return (
        <div className="flex min-w-0 flex-col gap-2">
            <Label htmlFor={id}>{label}</Label>
            <Select
                name={name}
                items={options}
                value={value === null ? '' : String(value)}
                onValueChange={(next) => change(next || null)}
                disabled={disabled}
            >
                <SelectTrigger id={id} className="min-w-0">
                    <SelectValue placeholder="Choose…" />
                </SelectTrigger>
                <SelectContent>
                    {options.map((item) => (
                        <SelectItem key={item.value} value={item.value} disabled={item.disabled}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectContent>
            </Select>
        </div>
    );
}

export function TransportInput({ label, ...props }: ComponentProps<typeof Input> & { label: string }) {
    const id = useId();
    return (
        <div className="flex min-w-0 flex-col gap-2">
            <Label htmlFor={id}>{label}</Label>
            <Input id={id} {...props} />
        </div>
    );
}

export function TransportToggle({
    label,
    name,
    checked,
    change,
    ariaLabel,
}: {
    label: string;
    name: string;
    checked: boolean;
    ariaLabel?: string;
    change: (checked: boolean) => void;
}) {
    return (
        <label className="flex items-center gap-2 text-sm">
            <input
                aria-label={ariaLabel}
                name={name}
                type="checkbox"
                checked={checked}
                onChange={(event) => change(event.target.checked)}
            />
            {label}
        </label>
    );
}

export function FormErrors({ errors }: { errors: Record<string, unknown> }) {
    const messages = Object.values(errors).flatMap((value) =>
        typeof value === 'string'
            ? [value]
            : Array.isArray(value)
              ? value.filter((item) => typeof item === 'string')
              : [],
    );
    return messages.length > 0 ? (
        <ul role="alert" className="flex flex-col gap-1 text-sm text-destructive">
            {[...new Set(messages)].map((message) => (
                <li key={message}>{message}</li>
            ))}
        </ul>
    ) : null;
}

export function SaveTransport({ processing, label = 'Save' }: { processing: boolean; label?: string }) {
    return (
        <Button type="submit" loading={processing} disabled={processing}>
            {label}
        </Button>
    );
}

export function numeric(value: string | null) {
    return value === null || value === '' ? null : Number(value);
}
