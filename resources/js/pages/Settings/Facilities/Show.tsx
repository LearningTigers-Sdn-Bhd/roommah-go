import { Head, Link, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { FacilitySessionsCard } from '@/components/pms/facilities/facility-sessions-card';
import type {
    FacilityBookedBy,
    FacilityRow,
    FacilitySession,
    FacilitySettingsShared,
} from '@/components/pms/facilities/types';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = FacilitySettingsShared & {
    facility: FacilityRow;
    sessions: FacilitySession[];
    lengths: EnumOption[];
};

export default function FacilityShow({
    kind,
    basePath,
    taxes,
    bookedByOptions,
    rateBasisOptions,
    currency,
    facility,
    sessions,
    lengths,
}: Props) {
    const isActivity = kind === 'activity';
    const form = useForm({
        name: facility.name,
        code: facility.code,
        booked_by: facility.booked_by as FacilityBookedBy,
        capacity: facility.capacity,
        rate_basis: facility.rate_basis,
        charge_by_hand: facility.default_amount == null,
        default_amount: facility.default_amount ?? '',
        private_amount: facility.private_amount ?? '',
        needs_guide: facility.needs_guide,
        needs_boat: facility.needs_boat,
        active: facility.active,
        tax_ids: facility.tax_ids,
    });
    const basisItems = rateBasisOptions[form.data.booked_by] ?? [];
    const errors = form.errors as Record<string, string | undefined>;

    function toggleTax(id: number) {
        const next = form.data.tax_ids.includes(id)
            ? form.data.tax_ids.filter((t) => t !== id)
            : [...form.data.tax_ids, id];
        form.setData('tax_ids', next);
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            default_amount: d.charge_by_hand || d.default_amount === '' ? null : d.default_amount,
            private_amount: d.booked_by === 'person' && d.private_amount !== '' ? d.private_amount : null,
        }));
        form.put(`${basePath}/${facility.id}`, { preserveScroll: true });
    }

    return (
        <AppLayout
            title={facility.name}
            actions={
                <div className="flex flex-wrap gap-2">
                    <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        onClick={() => router.post(`${basePath}/${facility.id}/kind`, {}, { preserveScroll: true })}
                    >
                        {isActivity ? 'Move to Facilities' : 'Move to Activities'}
                    </Button>
                    <Link href={basePath} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Back to {isActivity ? 'Activities' : 'Facilities'}
                    </Link>
                </div>
            }
        >
            <Head title={facility.name} />
            {!facility.active && (
                <div>
                    <Badge variant="secondary">Unavailable</Badge>
                </div>
            )}
            <div className="grid gap-6 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Details</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={submit} className="flex flex-col gap-4">
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-name">Name</Label>
                                    <Input
                                        id="det-name"
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                        required
                                    />
                                    {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-code">Charge code</Label>
                                    <Input
                                        id="det-code"
                                        value={form.data.code}
                                        onChange={(e) => form.setData('code', e.target.value)}
                                    />
                                    {errors.code && <p className="text-xs text-destructive">{errors.code}</p>}
                                </div>
                            </div>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-booked-by">Booked by</Label>
                                    <Select
                                        name="booked_by"
                                        items={bookedByOptions}
                                        value={form.data.booked_by}
                                        onValueChange={(v) => v && form.setData('booked_by', v as FacilityBookedBy)}
                                    >
                                        <SelectTrigger id="det-booked-by">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {bookedByOptions.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-cap">How many</Label>
                                    <Input
                                        id="det-cap"
                                        type="number"
                                        min={1}
                                        max={9999}
                                        value={form.data.capacity}
                                        onChange={(e) => form.setData('capacity', Number(e.target.value))}
                                        required
                                    />
                                </div>
                            </div>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-rate">Rate ({currency})</Label>
                                    <Input
                                        id="det-rate"
                                        type="number"
                                        step="0.01"
                                        min="0"
                                        disabled={form.data.charge_by_hand}
                                        value={form.data.default_amount}
                                        onChange={(e) => form.setData('default_amount', e.target.value)}
                                    />
                                    {errors.default_amount && (
                                        <p className="text-xs text-destructive">{errors.default_amount}</p>
                                    )}
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-basis">Per</Label>
                                    <Select
                                        name="rate_basis"
                                        items={basisItems}
                                        value={form.data.rate_basis}
                                        onValueChange={(v) => v && form.setData('rate_basis', v)}
                                    >
                                        <SelectTrigger id="det-basis">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {basisItems.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                            </div>
                            <Label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={form.data.charge_by_hand}
                                    onChange={(e) => form.setData('charge_by_hand', e.target.checked)}
                                />
                                Charge by hand
                            </Label>
                            {form.data.booked_by === 'person' && (
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="det-priv">Private price ({currency}, optional)</Label>
                                    <Input
                                        id="det-priv"
                                        type="number"
                                        step="0.01"
                                        min="0"
                                        value={form.data.private_amount}
                                        onChange={(e) => form.setData('private_amount', e.target.value)}
                                    />
                                </div>
                            )}
                            {isActivity && (
                                <div className="flex flex-wrap gap-4">
                                    <Label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={form.data.needs_guide}
                                            onChange={(e) => form.setData('needs_guide', e.target.checked)}
                                        />
                                        Needs a guide
                                    </Label>
                                    <Label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={form.data.needs_boat}
                                            onChange={(e) => form.setData('needs_boat', e.target.checked)}
                                        />
                                        Needs a boat
                                    </Label>
                                </div>
                            )}
                            {taxes.length > 0 && (
                                <div className="flex flex-col gap-1.5">
                                    <span className="text-sm font-medium">Taxes</span>
                                    <div className="flex flex-wrap gap-3">
                                        {taxes.map((t) => (
                                            <Label key={t.id} className="flex items-center gap-2 text-sm">
                                                <input
                                                    type="checkbox"
                                                    checked={form.data.tax_ids.includes(t.id)}
                                                    onChange={() => toggleTax(t.id)}
                                                />
                                                {t.name}
                                            </Label>
                                        ))}
                                    </div>
                                </div>
                            )}
                            <Label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={form.data.active}
                                    onChange={(e) => form.setData('active', e.target.checked)}
                                />
                                Available
                            </Label>
                            {errors.facility && (
                                <p role="alert" className="text-xs text-destructive">
                                    {errors.facility}
                                </p>
                            )}
                            <div>
                                <Button type="submit" loading={form.processing}>
                                    Save details
                                </Button>
                            </div>
                        </form>
                    </CardContent>
                </Card>
                <FacilitySessionsCard
                    facilityName={facility.name}
                    sessionsUrl={`${basePath}/${facility.id}/sessions`}
                    sessions={sessions}
                    lengths={lengths}
                />
            </div>
        </AppLayout>
    );
}
