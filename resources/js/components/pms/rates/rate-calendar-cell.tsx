import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type RateCell = { date: string; amount: string | null; min_stay: number | null; stop_sell: boolean };

export function RateCalendarCellEditor({
    cell,
    plan,
    planId,
    unitTypeId,
    derived,
    action,
}: {
    cell: RateCell;
    plan: string;
    planId: number;
    unitTypeId: number;
    derived: boolean;
    action: string;
}) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="ghost" size="xs" />} aria-label={`Edit ${plan} for ${cell.date}`}>
                {cell.stop_sell ? 'Stop' : (cell.amount ?? '—')}
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>
                        {plan} · {cell.date}
                    </DialogTitle>
                </DialogHeader>
                <Form
                    action={action}
                    method="put"
                    onSuccess={() => setOpen(false)}
                    transform={(data) => ({
                        rate_plan_id: planId,
                        unit_type_id: unitTypeId,
                        from: cell.date,
                        to: cell.date,
                        amount: derived ? null : data.amount || null,
                        min_stay: data.min_stay || null,
                        stop_sell: data.stop_sell === 'on',
                    })}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-3">
                                {derived ? (
                                    <p className="text-sm text-muted-foreground">Price follows the base plan.</p>
                                ) : (
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="calendar-amount">Price</Label>
                                        <Input
                                            id="calendar-amount"
                                            name="amount"
                                            inputMode="decimal"
                                            defaultValue={cell.amount ?? ''}
                                        />
                                    </div>
                                )}
                                <div className="grid gap-1.5">
                                    <Label htmlFor="calendar-min-stay">Minimum stay</Label>
                                    <Input
                                        id="calendar-min-stay"
                                        name="min_stay"
                                        type="number"
                                        min="1"
                                        defaultValue={cell.min_stay ?? ''}
                                    />
                                </div>
                                <Label className="flex items-center gap-2">
                                    <input type="checkbox" name="stop_sell" defaultChecked={cell.stop_sell} />
                                    Stop sell
                                </Label>
                                {Object.entries(errors).map(([field, text]) => (
                                    <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                        {text}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <Button variant="outline" onClick={() => setOpen(false)}>
                                    Cancel
                                </Button>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    disabled={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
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
