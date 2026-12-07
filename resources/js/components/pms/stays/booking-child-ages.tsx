import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function BookingChildAges({
    ages,
    onChange,
    error,
}: {
    ages: string[];
    onChange: (values: string[]) => void;
    error?: string;
}) {
    const id = useId();
    return (
        <fieldset className="grid gap-2">
            <legend className="sr-only">Children</legend>
            <div className="grid max-w-40 gap-1.5">
                <Label htmlFor={id}>Children</Label>
                <Input
                    id={id}
                    type="number"
                    min="0"
                    max="50"
                    value={ages.length}
                    onChange={(event) => {
                        const count = Math.max(0, Math.min(50, Math.trunc(Number(event.target.value))));
                        onChange(Array.from({ length: count }, (_, i) => ages[i] ?? ''));
                    }}
                />
            </div>
            {ages.length > 0 && (
                <div className="grid gap-2 sm:grid-cols-4">
                    {ages.map((age, i) => (
                        <div className="grid gap-1.5" key={i}>
                            <Label htmlFor={`${id}-age-${i}`}>Age of child {i + 1}</Label>
                            <Input
                                id={`${id}-age-${i}`}
                                type="number"
                                min="0"
                                max="17"
                                value={age}
                                required
                                onChange={(event) =>
                                    onChange(ages.map((value, j) => (i === j ? event.target.value : value)))
                                }
                            />
                        </div>
                    ))}
                </div>
            )}
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
        </fieldset>
    );
}
import { useId } from 'react';
