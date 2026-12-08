import { addBookingDays } from '@/lib/booking-dates';
import { Label } from '@/components/ui/label';

export type PackageActivityOption = {
    id: number;
    rate_plan_id: number;
    name: string;
    day_offset: number;
    is_default_selected: boolean;
};

type Selection = Record<number, boolean>;

export function packageActivityPicks(
    options: PackageActivityOption[],
    selection: Selection,
    arrival: string,
    departure: string,
) {
    return options
        .filter((option) => selection[option.id] ?? option.is_default_selected)
        .map((option) => {
            const day = addBookingDays(arrival, option.day_offset);
            return { rate_plan_activity_id: option.id, activity_date: day > departure ? departure : day };
        });
}

export function PackageActivityFields({
    options,
    selection,
    onChange,
    error,
}: {
    options: PackageActivityOption[];
    selection: Selection;
    onChange: (selection: Selection) => void;
    error?: string;
}) {
    if (!options.length) return null;
    return (
        <fieldset className="grid gap-2">
            <legend className="font-medium">Package activities</legend>
            {options.map((option) => (
                <Label key={option.id} className="flex items-center gap-2">
                    <input
                        type="checkbox"
                        checked={selection[option.id] ?? option.is_default_selected}
                        onChange={(event) => onChange({ ...selection, [option.id]: event.target.checked })}
                    />
                    {option.name} · Day {option.day_offset + 1}
                </Label>
            ))}
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
        </fieldset>
    );
}
