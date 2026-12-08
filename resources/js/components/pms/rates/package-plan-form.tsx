import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

type UnitType = { id: number; name: string };
type ExtraPlan = { id: number; name: string };

export type PackagePlan = {
    id: number;
    name: string;
    fixed_nights?: number | null;
    package_unit?: string | null;
    extra_night_rate_plan_id?: number | null;
    drop_out_pricing?: string | null;
    single_supplement?: string;
    extra_adult_amount?: string;
    extra_child_amount?: string;
};

export function PackagePlanForm({
    plan,
    unitTypes,
    linked,
    extraPlans,
    unitOptions,
    dropOutOptions,
    listUrl,
    basis,
    currency,
    onClose,
}: {
    plan?: PackagePlan;
    unitTypes: UnitType[];
    linked: number[];
    extraPlans: ExtraPlan[];
    unitOptions: EnumOption[];
    dropOutOptions: EnumOption[];
    listUrl: string;
    basis: string;
    currency: string;
    onClose: () => void;
}) {
    const url = plan ? `${listUrl}/${plan.id}` : listUrl;
    const extraItems = [
        { value: '', label: 'None (do not extend)' },
        ...extraPlans.map((p) => ({ value: String(p.id), label: p.name })),
    ];

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogPopup bottomStickOnMobile={false} className="fixed inset-y-0 end-0 max-h-none rounded-none">
                <DialogHeader>
                    <DialogTitle>{plan ? `Edit package · ${plan.name}` : 'New package plan'}</DialogTitle>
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
                                <input type="hidden" name="pricing_basis" value={basis} />
                                <Label className="grid gap-1.5">
                                    Name
                                    <Input name="name" defaultValue={plan?.name} required maxLength={100} />
                                </Label>
                                <fieldset className="grid gap-2">
                                    <legend className="mb-1 text-sm font-medium">Unit types</legend>
                                    {unitTypes.map((choice) => (
                                        <Label key={choice.id} className="flex items-center gap-2">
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
                                        Nights (0 = day package)
                                        <Input
                                            name="fixed_nights"
                                            type="number"
                                            min={0}
                                            max={30}
                                            required
                                            defaultValue={plan?.fixed_nights ?? 2}
                                        />
                                    </Label>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="package-unit">Priced</Label>
                                        <Select
                                            name="package_unit"
                                            items={unitOptions}
                                            defaultValue={plan?.package_unit ?? unitOptions[0]?.value ?? 'per_guest'}
                                        >
                                            <SelectTrigger id="package-unit">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {unitOptions.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                    <Label className="grid gap-1.5">
                                        Single supplement ({currency})
                                        <Input
                                            name="single_supplement"
                                            type="number"
                                            step="0.01"
                                            min={0}
                                            defaultValue={plan?.single_supplement ?? '0.00'}
                                        />
                                    </Label>
                                    <Label className="grid gap-1.5">
                                        Extra adult ({currency})
                                        <Input
                                            name="extra_adult_amount"
                                            type="number"
                                            step="0.01"
                                            min={0}
                                            defaultValue={plan?.extra_adult_amount ?? '0.00'}
                                        />
                                    </Label>
                                    <Label className="grid gap-1.5">
                                        Extra child ({currency})
                                        <Input
                                            name="extra_child_amount"
                                            type="number"
                                            step="0.01"
                                            min={0}
                                            defaultValue={plan?.extra_child_amount ?? '0.00'}
                                        />
                                    </Label>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="drop-out-pricing">When a guest drops out</Label>
                                        <Select
                                            name="drop_out_pricing"
                                            items={dropOutOptions}
                                            defaultValue={
                                                plan?.drop_out_pricing ?? dropOutOptions[0]?.value ?? 'keep_price'
                                            }
                                        >
                                            <SelectTrigger id="drop-out-pricing">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {dropOutOptions.map((o) => (
                                                    <SelectItem key={o.value} value={o.value}>
                                                        {o.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor="extra-night-plan">Extra nights rate plan</Label>
                                    <Select
                                        name="extra_night_rate_plan_id"
                                        items={extraItems}
                                        defaultValue={
                                            plan?.extra_night_rate_plan_id ? String(plan.extra_night_rate_plan_id) : ''
                                        }
                                    >
                                        <SelectTrigger id="extra-night-plan">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {extraItems.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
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
