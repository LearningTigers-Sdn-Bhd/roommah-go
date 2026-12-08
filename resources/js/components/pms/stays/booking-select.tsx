import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export function BookingSelect({
    name,
    label,
    options,
    value,
    onChange,
    error,
}: {
    name: string;
    label: string;
    options: EnumOption[];
    value?: string;
    onChange?: (value: string) => void;
    error?: string;
}) {
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={name}>{label}</Label>
            <Select items={options} name={name} value={value} onValueChange={(next) => onChange?.(next ?? '')}>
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
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
        </div>
    );
}
