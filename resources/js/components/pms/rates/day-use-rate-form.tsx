import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type UnitType = { id: number; name: string };
export type DayUsePlan = {
    id: number;
    name: string;
    day_use_min_hours?: number | null;
    day_use_max_hours?: number | null;
    day_use_from?: number | null;
    day_use_until?: number | null;
};

function clock(minutes?: number | null) {
    if (minutes == null) return '';
    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
}

export function DayUseRateForm({
    plan,
    pricing,
    unitTypes,
    linked,
    listUrl,
    basis,
    today,
    currency,
    onClose,
}: {
    plan?: DayUsePlan;
    pricing?: boolean;
    unitTypes: UnitType[];
    linked: number[];
    listUrl: string;
    basis: string;
    today: string;
    currency: string;
    onClose: () => void;
}) {
    const url = plan ? `${listUrl}/${plan.id}${pricing ? '/hour-prices' : ''}` : listUrl;
    const title = pricing ? `Hour prices · ${plan?.name}` : plan ? 'Edit day-use plan' : 'New day-use plan';
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogPopup bottomStickOnMobile={false} className="fixed inset-y-0 end-0 max-h-none rounded-none">
                <DialogHeader>
                    <DialogTitle>{title}</DialogTitle>
                </DialogHeader>
                <Form
                    action={url}
                    method={plan ? 'put' : 'post'}
                    onSuccess={onClose}
                    className="flex min-h-0 flex-1 flex-col"
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                {pricing ? (
                                    <HourPriceFields
                                        unitTypes={unitTypes.filter((u) => linked.includes(u.id))}
                                        plan={plan}
                                        today={today}
                                        currency={currency}
                                    />
                                ) : (
                                    <PlanFields plan={plan} basis={basis} unitTypes={unitTypes} linked={linked} />
                                )}
                                {Object.entries(errors).map(([field, message]) => (
                                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                        {message}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={onClose}>
                                    Cancel
                                </Button>
                                <Button type="submit" loading={processing} disabled={processing}>
                                    Save
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}

function PlanFields({
    plan,
    basis,
    unitTypes,
    linked,
}: {
    plan?: DayUsePlan;
    basis: string;
    unitTypes: UnitType[];
    linked: number[];
}) {
    return (
        <>
            <input type="hidden" name="pricing_basis" value={basis} />
            <Label className="grid gap-1.5">
                Name
                <Input name="name" defaultValue={plan?.name} required maxLength={100} />
            </Label>
            <fieldset className="grid gap-2">
                <legend className="mb-2 text-sm font-medium">Unit types</legend>
                {unitTypes.map((choice) => (
                    <Label key={choice.id} className="flex gap-2">
                        <input
                            type="checkbox"
                            name="unit_type_ids[]"
                            value={choice.id}
                            defaultChecked={linked.includes(choice.id)}
                        />
                        {choice.name}
                    </Label>
                ))}
            </fieldset>
            <div className="grid gap-4 sm:grid-cols-2">
                <Label className="grid gap-1.5">
                    Minimum hours
                    <Input
                        name="day_use_min_hours"
                        type="number"
                        min={1}
                        max={23}
                        required
                        defaultValue={plan?.day_use_min_hours ?? 2}
                    />
                </Label>
                <Label className="grid gap-1.5">
                    Maximum hours
                    <Input
                        name="day_use_max_hours"
                        type="number"
                        min={1}
                        max={23}
                        required
                        defaultValue={plan?.day_use_max_hours ?? 6}
                    />
                </Label>
                <Label className="grid gap-1.5">
                    Sold from
                    <Input name="day_use_from" type="time" defaultValue={clock(plan?.day_use_from)} />
                </Label>
                <Label className="grid gap-1.5">
                    Sold until
                    <Input name="day_use_until" type="time" defaultValue={clock(plan?.day_use_until)} />
                </Label>
            </div>
        </>
    );
}

function HourPriceFields({
    unitTypes,
    today,
    currency,
    plan,
}: {
    unitTypes: UnitType[];
    today: string;
    currency: string;
    plan?: DayUsePlan;
}) {
    const items = unitTypes.map((item) => ({ value: String(item.id), label: item.name }));
    return (
        <>
            <div className="grid gap-1.5">
                <Label htmlFor="hour-price-unit-type">Unit type</Label>
                <Select name="unit_type_id" items={items} defaultValue={items[0]?.value} required>
                    <SelectTrigger id="hour-price-unit-type">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {items.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
                <Label className="grid gap-1.5">
                    From
                    <Input name="from" type="date" min={today} defaultValue={today} required />
                </Label>
                <Label className="grid gap-1.5">
                    Through
                    <Input name="until" type="date" min={today} defaultValue={today} required />
                </Label>
                <Label className="grid gap-1.5">
                    Hours
                    <Input
                        name="hours"
                        type="number"
                        min={plan?.day_use_min_hours ?? 1}
                        max={plan?.day_use_max_hours ?? 23}
                        required
                    />
                </Label>
                <Label className="grid gap-1.5">
                    Price ({currency})<Input name="amount" type="number" step="0.01" min={0} required />
                </Label>
            </div>
            <Label className="flex gap-2">
                <input type="checkbox" name="stop_sell" value="true" />
                Stop sell for these dates
            </Label>
        </>
    );
}
