import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function BookingDateField({
    name,
    label,
    value,
    defaultValue,
    onChange,
    error,
    readOnly,
}: {
    name: string;
    label: string;
    value?: string;
    defaultValue?: string;
    onChange?: (value: string) => void;
    error?: string;
    readOnly?: boolean;
}) {
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={name}>{label}</Label>
            <Input
                id={name}
                name={name}
                type="date"
                defaultValue={defaultValue}
                value={value}
                onChange={(event) => onChange?.(event.target.value)}
                readOnly={readOnly}
                required
            />
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
        </div>
    );
}
