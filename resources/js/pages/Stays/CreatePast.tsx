import { Head, Link, router, usePage } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type NamedOption = { id: number; name: string };
type UnitOption = { id: number; name: string; unit_type_id: number };

type Props = {
    mode: 'past' | 'migrated' | 'old';
    goLiveDate: string;
    businessDate: string;
    canEnterMigratedStay: boolean;
    unitTypes: NamedOption[];
    units: UnitOption[];
    ratePlans: NamedOption[];
    storeUrl: string;
    staysUrl: string;
};

export default function CreatePast({
    mode: initialMode,
    goLiveDate,
    businessDate,
    canEnterMigratedStay,
    unitTypes,
    units,
    ratePlans,
    storeUrl,
    staysUrl,
}: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const [mode, setMode] = useState<'past' | 'migrated' | 'old'>(initialMode);
    const [alreadyCheckedOut, setAlreadyCheckedOut] = useState(initialMode === 'old');
    const [unitTypeId, setUnitTypeId] = useState(String(unitTypes[0]?.id ?? ''));
    const [unitId, setUnitId] = useState(String(units[0]?.id ?? ''));
    const [ratePlanId, setRatePlanId] = useState(String(ratePlans[0]?.id ?? ''));
    const [arrivalDate, setArrivalDate] = useState('');
    const [departureDate, setDepartureDate] = useState('');
    const [guestName, setGuestName] = useState('');
    const [reason, setReason] = useState('');
    const [oldFolio, setOldFolio] = useState<'one_amount' | 'copy_line_by_line'>('one_amount');
    const [openingAmount, setOpeningAmount] = useState('');
    const [legacyNumber, setLegacyNumber] = useState('');
    const [submitting, setSubmitting] = useState(false);

    const onSubmit = (e: FormEvent) => {
        e.preventDefault();
        setSubmitting(true);
        router.post(
            storeUrl,
            {
                mode,
                already_checked_out: mode === 'old' ? true : alreadyCheckedOut,
                unit_type_id: Number(unitTypeId),
                unit_id: unitId ? Number(unitId) : null,
                rate_plan_id: Number(ratePlanId),
                arrival_date: arrivalDate,
                departure_date: departureDate,
                adults: 2,
                guest_name: guestName,
                reason,
                old_folio: oldFolio,
                opening_amount: openingAmount,
                legacy_number: legacyNumber,
            },
            { onFinish: () => setSubmitting(false) },
        );
    };

    const errorMessage = page.props.errors?.past_stay ?? page.props.errors?.mode ?? null;

    return (
        <AppLayout
            title="Past & Migrated Stays"
            actions={
                <Link href={staysUrl} className={buttonVariants({ variant: 'outline' })}>
                    Back to stays
                </Link>
            }
        >
            <Head title="Past & Migrated Stays" />
            {errorMessage && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2.5 text-sm text-destructive-foreground"
                >
                    {errorMessage}
                </div>
            )}
            <form onSubmit={onSubmit} className="flex flex-col gap-4">
                <Card>
                    <CardHeader>
                        <CardTitle>Enter a stay that began before {businessDate}</CardTitle>
                        <CardDescription>
                            Go-live date: {goLiveDate}. Nights before go-live are never charged.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-4 sm:grid-cols-2">
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="mode">Stay mode</Label>
                            <select
                                id="mode"
                                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                value={mode}
                                onChange={(e) => setMode(e.target.value as Props['mode'])}
                            >
                                <option value="past">Past stay (entered late)</option>
                                {canEnterMigratedStay && (
                                    <option value="migrated">Migrated stay (began before go-live)</option>
                                )}
                                {canEnterMigratedStay && <option value="old">Old stay (ended before go-live)</option>}
                            </select>
                        </div>
                        {mode !== 'old' && (
                            <label className="flex items-center gap-2 self-end pb-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={alreadyCheckedOut}
                                    onChange={(e) => setAlreadyCheckedOut(e.target.checked)}
                                />
                                Guest already checked out
                            </label>
                        )}
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="arrival_date">Checked in</Label>
                            <Input
                                id="arrival_date"
                                type="date"
                                value={arrivalDate}
                                onChange={(e) => setArrivalDate(e.target.value)}
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="departure_date">Departure</Label>
                            <Input
                                id="departure_date"
                                type="date"
                                value={departureDate}
                                onChange={(e) => setDepartureDate(e.target.value)}
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="unit_type_id">Unit type</Label>
                            <select
                                id="unit_type_id"
                                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                value={unitTypeId}
                                onChange={(e) => setUnitTypeId(e.target.value)}
                            >
                                {unitTypes.map((ut) => (
                                    <option key={ut.id} value={ut.id}>
                                        {ut.name}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="unit_id">Unit</Label>
                            <select
                                id="unit_id"
                                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                value={unitId}
                                onChange={(e) => setUnitId(e.target.value)}
                            >
                                {units.map((u) => (
                                    <option key={u.id} value={u.id}>
                                        {u.name}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="rate_plan_id">Rate plan</Label>
                            <select
                                id="rate_plan_id"
                                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                value={ratePlanId}
                                onChange={(e) => setRatePlanId(e.target.value)}
                            >
                                {ratePlans.map((rp) => (
                                    <option key={rp.id} value={rp.id}>
                                        {rp.name}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <Label htmlFor="guest_name">Guest name</Label>
                            <Input
                                id="guest_name"
                                value={guestName}
                                onChange={(e) => setGuestName(e.target.value)}
                                required
                            />
                        </div>
                        {mode === 'migrated' && (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label htmlFor="old_folio">Bring in old folio</Label>
                                    <select
                                        id="old_folio"
                                        className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                                        value={oldFolio}
                                        onChange={(e) =>
                                            setOldFolio(e.target.value as 'one_amount' | 'copy_line_by_line')
                                        }
                                    >
                                        <option value="one_amount">One amount</option>
                                        <option value="copy_line_by_line">Copy line by line</option>
                                    </select>
                                </div>
                                {oldFolio === 'one_amount' && (
                                    <div className="grid grid-cols-2 gap-2">
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="opening_amount">Opening amount</Label>
                                            <Input
                                                id="opening_amount"
                                                value={openingAmount}
                                                onChange={(e) => setOpeningAmount(e.target.value)}
                                                placeholder="0.00"
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="legacy_number">Old folio no.</Label>
                                            <Input
                                                id="legacy_number"
                                                value={legacyNumber}
                                                onChange={(e) => setLegacyNumber(e.target.value)}
                                                placeholder="F1203"
                                            />
                                        </div>
                                    </div>
                                )}
                            </>
                        )}
                        <div className="flex flex-col gap-1.5 sm:col-span-2">
                            <Label htmlFor="reason">Reason</Label>
                            <Input
                                id="reason"
                                value={reason}
                                onChange={(e) => setReason(e.target.value)}
                                required
                            />
                        </div>
                        <div className="flex justify-end sm:col-span-2">
                            <Button type="submit" loading={submitting}>
                                Save {mode} stay
                            </Button>
                        </div>
                    </CardContent>
                </Card>
            </form>
        </AppLayout>
    );
}
