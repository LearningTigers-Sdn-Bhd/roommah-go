import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type Choice = { value: string; label: string };

export function RequestSelect({
    label,
    name,
    options,
    value,
}: {
    label: string;
    name: string;
    options: Choice[];
    value?: string;
}) {
    return (
        <div className="grid gap-1">
            <Label htmlFor={name}>{label}</Label>
            <Select name={name} items={options} defaultValue={value}>
                <SelectTrigger id={name}>
                    <SelectValue placeholder={label} />
                </SelectTrigger>
                <SelectPopup>
                    {options.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                            {option.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}

export function RequestDetails() {
    return (
        <div className="grid gap-1">
            <Label htmlFor="details">Details</Label>
            <textarea
                className="min-h-20 rounded-lg border border-input bg-background px-3 py-2 text-sm"
                id="details"
                name="details"
                maxLength={1000}
                required
                rows={3}
            />
        </div>
    );
}

export function RequestErrors({ errors }: { errors: Record<string, string> }) {
    const messages = Object.values(errors);
    if (!messages.length) return null;
    return (
        <p role="alert" className="text-sm text-destructive">
            {messages.join(' ')}
        </p>
    );
}
