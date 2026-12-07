import { Button as BaseButton } from '@base-ui/react/button';
import { useForm } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import { adjustmentInput, RateAdjustmentFields } from './rate-adjustment-fields';

type Unit = { id: number; name: string };

export function DerivedRateCreate({
    parent,
    choices,
    url,
    currency,
    onClose,
}: {
    parent: string;
    choices: Unit[];
    url: string;
    currency: string;
    onClose: () => void;
}) {
    const form = useForm({
        name: `${parent} – `,
        direction: 'down',
        unit: 'percent',
        amount: '',
        unit_type_ids: choices.map((u) => u.id),
    });

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogPopup bottomStickOnMobile={false} className="fixed inset-y-0 end-0 max-h-none rounded-none">
                <DialogHeader>
                    <DialogTitle>Create rate plan from {parent}</DialogTitle>
                </DialogHeader>
                <form
                    className="flex min-h-0 flex-1 flex-col"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform((data) => ({
                            name: data.name,
                            unit_type_ids: data.unit_type_ids,
                            ...adjustmentInput(data),
                        }));
                        form.post(url, { onSuccess: onClose });
                    }}
                >
                    <DialogPanel className="grid gap-4">
                        <div className="grid gap-1.5">
                            <Label htmlFor="follower-name">Name</Label>
                            <Input
                                id="follower-name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                maxLength={100}
                                required
                            />
                        </div>
                        <RateAdjustmentFields
                            draft={form.data}
                            currency={currency}
                            onChange={(key, value) => form.setData(key, value)}
                        />
                        <fieldset className="grid gap-2">
                            <legend className="mb-2 text-sm font-medium">Unit types</legend>
                            {choices.map((choice) => (
                                <Label className="flex items-center gap-2" key={choice.id}>
                                    <input
                                        type="checkbox"
                                        checked={form.data.unit_type_ids.includes(choice.id)}
                                        onChange={(e) =>
                                            form.setData(
                                                'unit_type_ids',
                                                e.target.checked
                                                    ? [...form.data.unit_type_ids, choice.id]
                                                    : form.data.unit_type_ids.filter((id) => id !== choice.id),
                                            )
                                        }
                                    />
                                    {choice.name}
                                </Label>
                            ))}
                        </fieldset>
                        {Object.entries(form.errors).map(([field, error]) => (
                            <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                {error}
                            </p>
                        ))}
                    </DialogPanel>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={onClose}>
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            loading={form.processing}
                            disabled={form.processing}
                            render={<BaseButton focusableWhenDisabled />}
                        >
                            Create plan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogPopup>
        </Dialog>
    );
}
