import { Form } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { BookingSelect } from '@/components/pms/stays/booking-select';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type DayUseAction = { label: string; url: string; status?: string };

export function DayUseActions({ actions, hours }: { actions: DayUseAction[]; hours: string }) {
    const [active, setActive] = useState<DayUseAction | null>(null);
    return (
        <div className="flex flex-wrap gap-2">
            {actions.map((action) => (
                <Button key={action.label} variant="outline" size="sm" onClick={() => setActive(action)}>
                    {action.label}
                </Button>
            ))}
            {active && (
                <DayUseActionDialog key={active.label} action={active} hours={hours} close={() => setActive(null)} />
            )}
        </div>
    );
}

function DayUseActionDialog({ action, hours, close }: { action: DayUseAction; hours: string; close: () => void }) {
    const moving = action.url.endsWith('/unit-assignment');
    const [units, setUnits] = useState<{ id: number; name: string }[]>();
    const [lookupError, setLookupError] = useState('');
    useEffect(() => {
        if (!moving) return;
        const controller = new AbortController();
        fetch(action.url, { headers: { Accept: 'application/json' }, signal: controller.signal })
            .then((response) => {
                if (!response.ok) throw new Error('Could not load free units.');
                return response.json() as Promise<{ free_units: { id: number; name: string }[] }>;
            })
            .then((data) => setUnits(data.free_units))
            .catch((error: Error) => {
                if (!controller.signal.aborted) setLookupError(error.message);
            });
        return () => controller.abort();
    }, [action.url, moving]);

    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{action.label}</DialogTitle>
                </DialogHeader>
                <Form action={action.url} method="post" onSuccess={close}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                <p className="text-sm text-muted-foreground">{hours}</p>
                                {action.status && <input type="hidden" name="status" value={action.status} />}
                                {moving && (
                                    <>
                                        <BookingSelect
                                            name="unit_id"
                                            label="Free unit"
                                            options={(units ?? []).map((u) => ({
                                                value: String(u.id),
                                                label: u.name,
                                            }))}
                                        />
                                        <Label className="grid gap-1.5">
                                            Reason
                                            <Input name="reason" maxLength={500} required />
                                        </Label>
                                        {units?.length === 0 && (
                                            <p className="text-sm text-muted-foreground">No other units are free.</p>
                                        )}
                                        {lookupError && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {lookupError}
                                            </p>
                                        )}
                                    </>
                                )}
                                {Object.values(errors).map((error) => (
                                    <p key={error} role="alert" className="text-sm text-destructive-foreground">
                                        {error}
                                    </p>
                                ))}
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={close}>
                                    Back
                                </Button>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    disabled={processing || (moving && !units?.length)}
                                >
                                    {action.label}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
