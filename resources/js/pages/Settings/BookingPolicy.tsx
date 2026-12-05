import { Head, Link, useForm } from '@inertiajs/react';
import { useRef } from 'react';

import type { CancellationPolicy } from '@/components/pms/booking/booking-api';
import type { Choice } from '@/components/pms/booking/staff-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

type Step = { id: number; days_before: string; value: string };
type FeeMode = CancellationPolicy['mode'];
type FeeBasis = CancellationPolicy['basis'];
type Props = { base: string; currency: string; policy: CancellationPolicy; modes: Choice[]; bases: Choice[] };

export default function BookingPolicy({ base, currency, policy, modes, bases }: Props) {
    const nextId = useRef((policy.steps?.length ?? 0) + 1);
    const form = useForm({
        mode: policy.mode,
        basis: policy.basis,
        steps: (policy.steps ?? []).map((step, id) => ({
            id,
            days_before: String(step.days_before),
            value: step.value,
        })),
    });

    function changeMode(mode: FeeMode) {
        const steps =
            form.data.steps.length > 0 ? form.data.steps : [{ id: nextId.current++, days_before: '0', value: '' }];
        form.setData({
            mode,
            basis: mode === 'percent' ? form.data.basis : 'stay',
            steps: steps.map((step) => ({ ...step, value: form.data.mode === 'free' ? step.value : '' })),
        });
    }

    function changeStep(id: number, change: Partial<Step>) {
        form.setData(
            'steps',
            form.data.steps.map((step) => (step.id === id ? { ...step, ...change } : step)),
        );
    }

    return (
        <AppLayout title="Booking cancellation policy">
            <Head title="Booking cancellation policy" />
            <Link href={base} className="text-sm underline">
                Booking website settings
            </Link>
            <Card className="max-w-3xl">
                <CardHeader>
                    <CardTitle>Cancellation fees</CardTitle>
                </CardHeader>
                <CardContent>
                    <form
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.transform((data) => ({
                                mode: data.mode,
                                basis: data.basis,
                                steps:
                                    data.mode === 'free'
                                        ? []
                                        : data.steps.map((step) => ({
                                              days_before: Number(step.days_before),
                                              value: step.value,
                                          })),
                            }));
                            form.put(`${base}/cancellation-policy`);
                        }}
                    >
                        <div className="grid gap-1">
                            <Label htmlFor="booking-fee-mode">Fee type</Label>
                            <Select
                                items={modes}
                                name="mode"
                                value={form.data.mode}
                                onValueChange={(value) => value && changeMode(value as FeeMode)}
                            >
                                <SelectTrigger id="booking-fee-mode">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {modes.map((mode) => (
                                        <SelectItem key={mode.value} value={mode.value}>
                                            {mode.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                        {form.data.mode === 'percent' && (
                            <div className="grid gap-1">
                                <Label htmlFor="booking-fee-basis">Apply the percentage to</Label>
                                <Select
                                    items={bases}
                                    name="basis"
                                    value={form.data.basis}
                                    onValueChange={(value) => value && form.setData('basis', value as FeeBasis)}
                                >
                                    <SelectTrigger id="booking-fee-basis">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {bases.map((basis) => (
                                            <SelectItem key={basis.value} value={basis.value}>
                                                {basis.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                        )}
                        {form.data.mode !== 'free' && (
                            <fieldset className="grid gap-3 rounded-lg border p-4">
                                <legend className="px-1 font-medium">Notice thresholds</legend>
                                {form.data.steps.map((step) => (
                                    <div key={step.id} className="grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]">
                                        <div className="grid gap-1">
                                            <Label htmlFor={`step-days-${step.id}`}>Days or more before arrival</Label>
                                            <Input
                                                id={`step-days-${step.id}`}
                                                type="number"
                                                min={0}
                                                max={365}
                                                required
                                                value={step.days_before}
                                                onChange={(event) =>
                                                    changeStep(step.id, { days_before: event.target.value })
                                                }
                                                onBlur={() =>
                                                    form.setData(
                                                        'steps',
                                                        [...form.data.steps].sort(
                                                            (a, b) => Number(b.days_before) - Number(a.days_before),
                                                        ),
                                                    )
                                                }
                                            />
                                        </div>
                                        <div className="grid gap-1">
                                            <Label htmlFor={`step-amount-${step.id}`}>
                                                {form.data.mode === 'percent' ? 'Fee (%)' : `Fee (${currency})`}
                                            </Label>
                                            <Input
                                                id={`step-amount-${step.id}`}
                                                type="number"
                                                min={0}
                                                max={form.data.mode === 'percent' ? 100 : undefined}
                                                step="0.01"
                                                required
                                                value={step.value}
                                                onChange={(event) => changeStep(step.id, { value: event.target.value })}
                                            />
                                        </div>
                                        <Button
                                            type="button"
                                            variant="ghost"
                                            disabled={form.data.steps.length <= 1}
                                            onClick={() =>
                                                form.setData(
                                                    'steps',
                                                    form.data.steps.filter((row) => row.id !== step.id),
                                                )
                                            }
                                        >
                                            Remove step
                                        </Button>
                                    </div>
                                ))}
                                <div>
                                    <Button
                                        type="button"
                                        variant="outline"
                                        disabled={form.data.steps.length >= 20}
                                        onClick={() =>
                                            form.setData('steps', [
                                                ...form.data.steps,
                                                { id: nextId.current++, days_before: '', value: '' },
                                            ])
                                        }
                                    >
                                        Add step
                                    </Button>
                                </div>
                                <p className="text-sm text-muted-foreground">
                                    A zero fee is free. The final step also applies when the guest gives less notice.
                                </p>
                            </fieldset>
                        )}
                        {form.errors.steps && (
                            <p role="alert" className="text-sm">
                                {form.errors.steps}
                            </p>
                        )}
                        <div>
                            <Button type="submit" loading={form.processing}>
                                Save cancellation policy
                            </Button>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
