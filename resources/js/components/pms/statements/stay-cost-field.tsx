import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type CostStay = { id: number; unitId: number; reference: string };

export function StayCostField({
    stays,
    value,
    onChange,
    error,
}: {
    stays: CostStay[];
    value: number | null;
    onChange: (stay?: CostStay) => void;
    error?: string;
}) {
    const options = [
        { value: '', label: 'No linked stay' },
        ...stays.map((stay) => ({ value: String(stay.id), label: stay.reference })),
    ];
    return (
        <div className="grid gap-1.5">
            <Label htmlFor="cost-stay">Stay for cleaning or consumables</Label>
            <Select
                name="stay_id"
                value={value?.toString() ?? ''}
                items={options}
                onValueChange={(id) => onChange(stays.find((stay) => String(stay.id) === id))}
            >
                <SelectTrigger id="cost-stay">
                    <SelectValue placeholder="No linked stay" />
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
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}
