import { BookingChildAges } from '@/components/pms/stays/booking-child-ages';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type PackageLegUnitType = { id: number; name: string; sell_unit: 'unit' | 'bed' };
export type PackageLegMeta = {
    legOrder: number;
    propertyId: number | null;
    propertyName: string;
    defaultNights: number;
    thirdPartyName: string | null;
    unitTypes: PackageLegUnitType[];
};

export type PackageLineInput = { unit_type_id: number; adults: number; child_ages: (number | string)[] };
export type PackageLegInput = {
    property_id: number | null;
    hotel_name: string | null;
    confirmation_number: string | null;
    arrival_date: string;
    departure_date: string;
    lines: PackageLineInput[];
    activities: { rate_plan_activity_id: number; activity_date: string; quantity?: number }[];
};

export function PackageLegCard({
    index,
    leg,
    meta,
    onUpdate,
}: {
    index: number;
    leg: PackageLegInput;
    meta?: PackageLegMeta;
    onUpdate: (patch: Partial<PackageLegInput>) => void;
}) {
    const utItems = (meta?.unitTypes ?? []).map((u) => ({ value: String(u.id), label: u.name }));
    function updateLine(index: number, patch: Partial<PackageLineInput>) {
        onUpdate({ lines: leg.lines.map((line, i) => (i === index ? { ...line, ...patch } : line)) });
    }
    return (
        <Card>
            <CardHeader>
                <CardTitle>
                    Leg {index + 1} · {meta?.propertyName ?? leg.hotel_name ?? 'Stay'}
                </CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4 sm:grid-cols-2">
                <Label className="grid gap-1.5">
                    Arrival
                    <Input
                        type="date"
                        value={leg.arrival_date}
                        onChange={(e) => onUpdate({ arrival_date: e.target.value })}
                        required
                    />
                </Label>
                <Label className="grid gap-1.5">
                    Departure
                    <Input
                        type="date"
                        value={leg.departure_date}
                        onChange={(e) => onUpdate({ departure_date: e.target.value })}
                        required
                    />
                </Label>
                {leg.property_id === null ? (
                    <>
                        <Label className="grid gap-1.5">
                            Hotel name
                            <Input
                                value={leg.hotel_name ?? ''}
                                onChange={(e) => onUpdate({ hotel_name: e.target.value })}
                                required
                            />
                        </Label>
                        <Label className="grid gap-1.5">
                            Confirmation number
                            <Input
                                value={leg.confirmation_number ?? ''}
                                onChange={(e) => onUpdate({ confirmation_number: e.target.value || null })}
                            />
                        </Label>
                    </>
                ) : (
                    <>
                        {leg.lines.map((line, li) => (
                            <div key={li} className="grid gap-3 sm:col-span-2 sm:grid-cols-2">
                                <div className="grid gap-1.5">
                                    <Label htmlFor={`leg-${index}-ut-${li}`}>Unit type</Label>
                                    <Select
                                        name={`leg-${index}-ut-${li}`}
                                        items={utItems}
                                        value={String(line.unit_type_id)}
                                        onValueChange={(v) => updateLine(li, { unit_type_id: Number(v) })}
                                    >
                                        <SelectTrigger id={`leg-${index}-ut-${li}`}>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {utItems.map((o) => (
                                                <SelectItem key={o.value} value={o.value}>
                                                    {o.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                </div>
                                <Label className="grid gap-1.5">
                                    Adults
                                    <Input
                                        type="number"
                                        min={
                                            meta?.unitTypes.find((unit) => unit.id === line.unit_type_id)?.sell_unit ===
                                            'bed'
                                                ? 0
                                                : 1
                                        }
                                        max={50}
                                        value={line.adults}
                                        onChange={(e) => updateLine(li, { adults: Number(e.target.value) })}
                                    />
                                </Label>
                                <BookingChildAges
                                    ages={line.child_ages.map(String)}
                                    onChange={(ages) => updateLine(li, { child_ages: ages })}
                                />
                                {leg.lines.length > 1 && (
                                    <Button
                                        type="button"
                                        variant="outline"
                                        onClick={() => onUpdate({ lines: leg.lines.filter((_, i) => i !== li) })}
                                    >
                                        Remove unit
                                    </Button>
                                )}
                            </div>
                        ))}
                        <Button
                            type="button"
                            variant="outline"
                            disabled={!meta?.unitTypes.length || leg.lines.length >= 50}
                            onClick={() =>
                                onUpdate({
                                    lines: [
                                        ...leg.lines,
                                        { unit_type_id: meta?.unitTypes[0]?.id ?? 0, adults: 1, child_ages: [] },
                                    ],
                                })
                            }
                        >
                            Add unit
                        </Button>
                    </>
                )}
            </CardContent>
        </Card>
    );
}
