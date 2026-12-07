import { Button as BaseButton } from '@base-ui/react/button';
import { Form, Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { adjustmentInput, RateAdjustmentFields } from '@/components/pms/rates/rate-adjustment-fields';
import { Button, buttonVariants } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Plan = {
    id: number;
    name: string;
    parent_rate_plan_id: number | null;
    derivation: string | null;
    derivation_value: string | null;
};
type Preview = { unitType: string; parent: string | null; derived: string | null };
type Props = {
    view: { plan: Plan; parents: Plan[]; canCopyDiscounts: boolean };
    planUrl: string;
    listUrl: string;
    currency: string;
};

export default function Derivation({ view, planUrl, listUrl, currency }: Props) {
    const { plan, parents, canCopyDiscounts } = view;
    const form = useForm({
        parent: plan.parent_rate_plan_id ? String(plan.parent_rate_plan_id) : '',
        direction: plan.derivation_value?.startsWith('-') ? 'down' : 'up',
        unit: plan.derivation ?? 'percent',
        amount: plan.derivation_value?.replace(/^-/, '') ?? '',
        confirm: false,
    });
    const [preview, setPreview] = useState<Preview[]>([]);
    const [previewing, setPreviewing] = useState(false);
    const [previewError, setPreviewError] = useState('');
    const options = parents.map((p) => ({ label: p.name, value: String(p.id) }));
    const parentName = parents.find((parent) => parent.id === plan.parent_rate_plan_id)?.name;
    const input = () => ({
        parent_rate_plan_id: Number(form.data.parent) || null,
        confirm_clear_prices: form.data.confirm,
        ...adjustmentInput(form.data),
    });

    async function loadPreview() {
        setPreviewing(true);
        setPreviewError('');
        setPreview([]);
        try {
            const cookie = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/)?.[1] ?? '';
            const result = await fetch(`${planUrl}/derivation-previews`, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(cookie),
                },
                body: JSON.stringify(input()),
            });
            if (result.ok) setPreview(await result.json());
            else {
                const payload: { errors?: Record<string, string[]> } = await result.json();
                setPreviewError(Object.values(payload.errors ?? {})[0]?.[0] ?? 'The preview is unavailable.');
            }
        } catch {
            setPreviewError('The preview is unavailable.');
        } finally {
            setPreviewing(false);
        }
    }

    return (
        <AppLayout
            title={`${plan.name} pricing`}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${plan.name} pricing`} />
            <div className="grid max-w-2xl gap-4">
                {options.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        There are no eligible base plans for this rate plan.
                    </p>
                ) : (
                    <form
                        className="grid gap-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.transform(input);
                            form.put(`${planUrl}/derivation`);
                        }}
                    >
                        <div className="grid gap-1.5">
                            <Label htmlFor="base-plan">Base plan</Label>
                            <Select
                                name="parent_rate_plan_id"
                                items={options}
                                value={form.data.parent || null}
                                onValueChange={(value) => {
                                    form.setData('parent', value ?? '');
                                    setPreview([]);
                                }}
                            >
                                <SelectTrigger id="base-plan">
                                    <SelectValue placeholder="Choose a base plan" />
                                </SelectTrigger>
                                <SelectPopup>
                                    {options.map((option) => (
                                        <SelectItem key={option.value} value={option.value}>
                                            {option.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                        <RateAdjustmentFields
                            draft={form.data}
                            onChange={(key, value) => {
                                form.setData(key, value);
                                setPreview([]);
                            }}
                            currency={currency}
                        />
                        {!plan.parent_rate_plan_id && (
                            <Label className="flex items-start gap-2">
                                <input
                                    type="checkbox"
                                    name="confirm_clear_prices"
                                    checked={form.data.confirm}
                                    onChange={(e) => form.setData('confirm', e.target.checked)}
                                    required
                                />
                                Clear this plan’s default, daily, and occupancy prices. Its restrictions will stay in
                                place.
                            </Label>
                        )}
                        {Object.entries(form.errors).map(([field, error]) => (
                            <p key={field} role="alert" className="text-sm text-destructive-foreground">
                                {error}
                            </p>
                        ))}
                        <div className="flex flex-wrap gap-2">
                            <Button
                                type="button"
                                variant="outline"
                                disabled={!form.data.parent || !form.data.amount || previewing}
                                onClick={() => void loadPreview()}
                            >
                                Preview today’s prices
                            </Button>
                            <Button
                                type="submit"
                                loading={form.processing}
                                disabled={!form.data.parent || form.processing}
                                render={<BaseButton focusableWhenDisabled />}
                            >
                                Save derivation
                            </Button>
                        </div>
                    </form>
                )}
                {previewError && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {previewError}
                    </p>
                )}
                {preview.length > 0 && (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Unit type</TableHead>
                                <TableHead>{`Base plan (${currency})`}</TableHead>
                                <TableHead>{`Derived plan (${currency})`}</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {preview.map((row) => (
                                <TableRow key={row.unitType}>
                                    <TableCell>{row.unitType}</TableCell>
                                    <TableCell className="tabular-nums">{row.parent ?? '—'}</TableCell>
                                    <TableCell className="tabular-nums">{row.derived ?? '—'}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                )}
                {plan.parent_rate_plan_id && (
                    <div className="flex flex-wrap gap-2">
                        <Form
                            action={`${planUrl}/derivation`}
                            method="put"
                            transform={() => ({ parent_rate_plan_id: null })}
                        >
                            <Button type="submit" variant="outline">
                                Stop following
                            </Button>
                        </Form>
                        {canCopyDiscounts && (
                            <Form action={`${planUrl}/discount-copies`} method="post">
                                {({ errors }) => (
                                    <>
                                        <Button type="submit" variant="outline">
                                            Copy discounts from {parentName ?? 'base plan'}
                                        </Button>
                                        {errors.discounts && (
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors.discounts}
                                            </p>
                                        )}
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
