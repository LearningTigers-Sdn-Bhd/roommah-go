import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type AdjustmentDraft = { direction: string; unit: string; amount: string };

const directions = [
    { value: 'down', label: 'Down' },
    { value: 'up', label: 'Up' },
];

export function adjustmentInput(draft: AdjustmentDraft) {
    return {
        derivation: draft.unit,
        derivation_value: draft.amount === '' ? null : `${draft.direction === 'down' ? '-' : ''}${draft.amount}`,
    };
}

export function RateAdjustmentFields({
    draft,
    onChange,
    currency,
}: {
    draft: AdjustmentDraft;
    onChange: (key: keyof AdjustmentDraft, value: string) => void;
    currency: string;
}) {
    const units = [
        { value: 'percent', label: '%' },
        { value: 'amount', label: currency },
    ];
    return (
        <div className="grid gap-3 sm:grid-cols-3">
            <div className="grid gap-1.5">
                <Label htmlFor="derivation-direction">Direction</Label>
                <Select
                    name="direction"
                    value={draft.direction}
                    items={directions}
                    onValueChange={(value) => value && onChange('direction', value)}
                >
                    <SelectTrigger id="derivation-direction">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {directions.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor="derivation-amount">Adjustment</Label>
                <Input
                    id="derivation-amount"
                    type="number"
                    min="0"
                    step="0.01"
                    value={draft.amount}
                    onChange={(e) => onChange('amount', e.target.value)}
                    required
                />
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor="derivation-unit">Adjustment unit</Label>
                <Select
                    name="unit"
                    value={draft.unit}
                    items={units}
                    onValueChange={(value) => value && onChange('unit', value)}
                >
                    <SelectTrigger id="derivation-unit">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {units.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
        </div>
    );
}
