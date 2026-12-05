import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type Choice = { value: string; label: string };

export function BookingSettingField({
    name,
    label,
    value,
    type = 'text',
    maxLength,
    min,
    max,
    step,
}: {
    name: string;
    label: string;
    value?: string | number;
    type?: string;
    maxLength?: number;
    min?: number;
    max?: number;
    step?: string;
}) {
    return (
        <div className="grid gap-1">
            <Label htmlFor={name}>{label}</Label>
            <Input
                id={name}
                name={name}
                type={type}
                defaultValue={value}
                maxLength={maxLength}
                min={min}
                max={max}
                step={step}
            />
        </div>
    );
}

export function BookingChoice({
    id,
    name,
    label,
    value,
    choices,
}: {
    id: string;
    name: string;
    label: string;
    value?: string;
    choices: Choice[];
}) {
    return (
        <div className="grid gap-1">
            <Label htmlFor={id}>{label}</Label>
            <Select name={name} items={choices} defaultValue={value}>
                <SelectTrigger id={id}>
                    <SelectValue />
                </SelectTrigger>
                <SelectPopup>
                    {choices.map((option) => (
                        <SelectItem value={option.value} key={option.value}>
                            {option.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}

export function BookingFormErrors({ errors }: { errors: Record<string, string> }) {
    return Object.entries(errors).map(([key, error]) => (
        <p key={key} role="alert" className="text-sm">
            {error}
        </p>
    ));
}
