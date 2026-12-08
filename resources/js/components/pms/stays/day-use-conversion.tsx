import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { BookingSelect } from '@/components/pms/stays/booking-select';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import type { EnumOption } from '@/types/pms';

export type DayUseConversionProps = {
    url: string;
    start: string;
    end: string;
    plans: EnumOption[];
    canCollect: boolean;
};

export function DayUseConversion({ url, start, end, plans, canCollect }: DayUseConversionProps) {
    const [open, setOpen] = useState(false);
    const [plan, setPlan] = useState('');
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <Button type="button" variant="outline" size="sm" onClick={() => setOpen(true)}>
                Check out as day use
            </Button>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Check out as day use</DialogTitle>
                </DialogHeader>
                <Form action={url} method="post" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Label className="grid gap-1.5">
                                        Start
                                        <Input type="time" name="start_time" defaultValue={start} required />
                                    </Label>
                                    <Label className="grid gap-1.5">
                                        End
                                        <Input type="time" name="end_time" defaultValue={end} required />
                                    </Label>
                                </div>
                                <BookingSelect
                                    name="rate_plan_id"
                                    label="Rate plan"
                                    options={[{ value: '', label: 'No plan · enter price' }, ...plans]}
                                    value={plan}
                                    onChange={setPlan}
                                />
                                <Label className="grid gap-1.5">
                                    Price
                                    <Input type="number" name="amount" min={0} step="0.01" required={!plan} />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Reason
                                    <Input name="reason" maxLength={500} />
                                </Label>
                                {canCollect && (
                                    <Label className="flex gap-2">
                                        <input type="checkbox" name="collect_cash" value="true" />
                                        Record the remaining balance as paid in cash
                                    </Label>
                                )}
                                {Object.values(errors).map((error) => (
                                    <p key={error} role="alert" className="text-sm text-destructive-foreground">
                                        {error}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                                    Back
                                </Button>
                                <Button type="submit" loading={processing} disabled={processing}>
                                    Check out as day use
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
