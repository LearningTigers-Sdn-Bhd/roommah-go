import { useId } from 'react';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function CreditOverrideField({
    error,
    canOverride,
    value,
    onChange,
}: {
    error?: string;
    canOverride: boolean;
    value?: string;
    onChange?: (value: string) => void;
}) {
    const id = useId();
    if (!error) return null;

    return (
        <div className="grid gap-1.5">
            <p id={id + '-error'} role="alert" className="text-sm text-destructive-foreground">
                {error}
            </p>
            {canOverride && (
                <>
                    <Label htmlFor={id}>Credit override reason</Label>
                    <Input
                        id={id}
                        name="credit_override_reason"
                        maxLength={500}
                        aria-describedby={id + '-error'}
                        value={value}
                        onChange={onChange ? (event) => onChange(event.target.value) : undefined}
                    />
                </>
            )}
        </div>
    );
}
