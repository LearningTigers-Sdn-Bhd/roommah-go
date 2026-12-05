import { Form, Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    config: {
        showAmounts: boolean;
        revenueBase: string;
        defaultManagementFeePercent: string;
        revenueBaseOptions: EnumOption[];
        otaSources: { id: number; name: string; percent: string }[];
    };
    canManage: boolean;
    baseUrl: string;
};

export default function UnitOwnerConfiguration({ config, canManage, baseUrl }: Props) {
    const [revenueBase, setRevenueBase] = useState(config.revenueBase);

    return (
        <AppLayout
            title="Unit owner configuration"
            actions={
                <Link href={baseUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    <ArrowLeft className="size-3.5" aria-hidden="true" />
                    Back to unit owners
                </Link>
            }
        >
            <Head title="Unit owner configuration" />

            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Portal & statement defaults</CardTitle>
                    <CardDescription>
                        Changes apply to future statements. Issued statements keep their original snapshot.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={`${baseUrl}/configuration`} method="put" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <label className="flex items-start gap-3 text-sm">
                                    <input
                                        type="checkbox"
                                        name="unit_owner_show_amounts"
                                        value="true"
                                        defaultChecked={config.showAmounts}
                                        disabled={!canManage}
                                        className="mt-0.5 size-4 rounded border"
                                    />
                                    <span>
                                        <span className="font-medium">Show unit amounts to owners</span>
                                        <span className="block text-xs text-muted-foreground">
                                            Displays unit revenue on stays, dashboard, and 12-month forecast.
                                        </span>
                                    </span>
                                </label>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1.5">
                                        <Label>Revenue base</Label>
                                        <Select
                                            name="owner_revenue_base"
                                            items={config.revenueBaseOptions}
                                            value={revenueBase}
                                            onValueChange={(v) => setRevenueBase(v ?? 'before_ota')}
                                        >
                                            <SelectTrigger>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {config.revenueBaseOptions.map((opt) => (
                                                    <SelectItem key={opt.value} value={opt.value}>
                                                        {opt.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="default-fee">Default management fee (%)</Label>
                                        <Input
                                            id="default-fee"
                                            name="owner_default_management_fee_percent"
                                            defaultValue={config.defaultManagementFeePercent}
                                            disabled={!canManage}
                                            className="tabular-nums"
                                        />
                                        {errors.owner_default_management_fee_percent && (
                                            <p className="text-sm text-destructive-foreground">
                                                {errors.owner_default_management_fee_percent}
                                            </p>
                                        )}
                                    </div>
                                </div>

                                {canManage && (
                                    <div className="flex justify-end">
                                        <Button type="submit" loading={processing}>
                                            Save configuration
                                        </Button>
                                    </div>
                                )}
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>

            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>OTA commission percentages</CardTitle>
                    <CardDescription>
                        Used when revenue base is set to After OTA commission. Applies only to OTA booking sources.
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-3">
                    {config.otaSources.length === 0 ? (
                        <p className="text-sm text-muted-foreground">No OTA booking sources configured yet.</p>
                    ) : (
                        config.otaSources.map((src) => (
                            <Form
                                key={src.id}
                                action={`${baseUrl}/configuration/ota-commissions/${src.id}`}
                                method="put"
                                className="flex items-center justify-between gap-4 rounded-lg border px-4 py-3"
                            >
                                {({ processing }) => (
                                    <>
                                        <span className="font-medium">{src.name}</span>
                                        <div className="flex items-center gap-2">
                                            <Input
                                                aria-label={`${src.name} commission percent`}
                                                name="percent"
                                                defaultValue={src.percent}
                                                disabled={!canManage}
                                                className="w-24 tabular-nums"
                                            />
                                            <span className="text-sm text-muted-foreground">%</span>
                                            {canManage && (
                                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                                    Save
                                                </Button>
                                            )}
                                        </div>
                                    </>
                                )}
                            </Form>
                        ))
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
