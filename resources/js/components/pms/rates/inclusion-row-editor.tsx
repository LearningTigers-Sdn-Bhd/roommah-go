import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type InclusionChargeItem = {
    id: number;
    name: string;
    charging_unit: string;
    default_amount: string | null;
    active: boolean;
};

export type InclusionMealPeriod = {
    id: number;
    name: string;
    active: boolean;
    defaultStartsOn: string;
    defaultEndsOn: string;
};

export type InclusionRow = {
    id?: number | null;
    charge_item_id: number | null;
    meal_period_id: number | null;
    charging_unit: string;
    quantity: number;
    allocated_amount: string;
    starts_on: string;
    ends_on: string;
};

export function InclusionRowEditor({
    index,
    row,
    chargeItems,
    mealPeriods,
    itemOptions,
    periodOptions,
    chargingUnitOptions,
    startsOnOptions,
    endsOnOptions,
    currency,
    onUpdate,
    onMove,
    onRemove,
}: {
    index: number;
    row: InclusionRow;
    chargeItems: InclusionChargeItem[];
    mealPeriods: InclusionMealPeriod[];
    itemOptions: EnumOption[];
    periodOptions: EnumOption[];
    chargingUnitOptions: EnumOption[];
    startsOnOptions: EnumOption[];
    endsOnOptions: EnumOption[];
    currency: string;
    onUpdate: (patch: Partial<InclusionRow>) => void;
    onMove: (delta: number) => void;
    onRemove: () => void;
}) {
    return (
        <div className="grid gap-3 rounded-md border p-4 sm:grid-cols-3">
            <div className="grid gap-1.5">
                <Label htmlFor={`item-${index}`}>Charge item</Label>
                <Select
                    name={`item-${index}`}
                    items={itemOptions}
                    value={row.charge_item_id ? String(row.charge_item_id) : ''}
                    onValueChange={(v) => {
                        const item = chargeItems.find((c) => String(c.id) === v);
                        onUpdate({
                            charge_item_id: item?.id ?? null,
                            charging_unit: item?.charging_unit ?? row.charging_unit,
                            allocated_amount: item?.default_amount ?? row.allocated_amount,
                        });
                    }}
                >
                    <SelectTrigger id={`item-${index}`}>
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {itemOptions.map((o) => (
                            <SelectItem key={o.value} value={o.value}>
                                {o.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor={`meal-${index}`}>Meal period</Label>
                <Select
                    name={`meal-${index}`}
                    items={periodOptions}
                    value={row.meal_period_id ? String(row.meal_period_id) : ''}
                    onValueChange={(v) => {
                        const mp = mealPeriods.find((m) => String(m.id) === v);
                        onUpdate({
                            meal_period_id: mp?.id ?? null,
                            starts_on: mp?.defaultStartsOn ?? row.starts_on,
                            ends_on: mp?.defaultEndsOn ?? row.ends_on,
                        });
                    }}
                >
                    <SelectTrigger id={`meal-${index}`}>
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {periodOptions.map((o) => (
                            <SelectItem key={o.value} value={o.value}>
                                {o.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor={`unit-${index}`}>Charged</Label>
                <Select
                    name={`unit-${index}`}
                    items={chargingUnitOptions}
                    value={row.charging_unit}
                    onValueChange={(v) => v && onUpdate({ charging_unit: v })}
                >
                    <SelectTrigger id={`unit-${index}`}>
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {chargingUnitOptions.map((o) => (
                            <SelectItem key={o.value} value={o.value}>
                                {o.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <Label className="grid gap-1.5">
                Quantity
                <Input
                    type="number"
                    min={1}
                    value={row.quantity}
                    onChange={(e) => onUpdate({ quantity: Number(e.target.value) || 1 })}
                />
            </Label>
            <Label className="grid gap-1.5">
                Allocated amount ({currency})
                <Input
                    type="number"
                    min={0}
                    step="0.01"
                    value={row.allocated_amount}
                    onChange={(e) => onUpdate({ allocated_amount: e.target.value })}
                />
            </Label>
            <div className="grid grid-cols-2 gap-2">
                <div className="grid gap-1.5">
                    <Label htmlFor={`start-${index}`}>Starts</Label>
                    <Select
                        name={`start-${index}`}
                        items={startsOnOptions}
                        value={row.starts_on}
                        onValueChange={(v) => v && onUpdate({ starts_on: v })}
                    >
                        <SelectTrigger id={`start-${index}`}>
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {startsOnOptions.map((o) => (
                                <SelectItem key={o.value} value={o.value}>
                                    {o.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
                <div className="grid gap-1.5">
                    <Label htmlFor={`end-${index}`}>Ends</Label>
                    <Select
                        name={`end-${index}`}
                        items={endsOnOptions}
                        value={row.ends_on}
                        onValueChange={(v) => v && onUpdate({ ends_on: v })}
                    >
                        <SelectTrigger id={`end-${index}`}>
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {endsOnOptions.map((o) => (
                                <SelectItem key={o.value} value={o.value}>
                                    {o.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
            </div>
            <div className="flex flex-wrap gap-2 sm:col-span-3">
                <Button type="button" size="sm" variant="ghost" onClick={() => onMove(-1)}>
                    Move up
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={() => onMove(1)}>
                    Move down
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={onRemove}>
                    Remove
                </Button>
            </div>
        </div>
    );
}
