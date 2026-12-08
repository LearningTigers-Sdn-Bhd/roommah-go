import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type PackageAgeGroup = { id: number; label: string; min_age: number; max_age: number };
export type PackageChildAmount = { age_group_id: number; amount: string };
export type PackagePriceRow = {
    id?: number | null;
    unit_type_id: number | null;
    arrival_from: string;
    arrival_to: string;
    min_pax: number | null;
    max_pax: number | null;
    amount: string;
    child_amounts: PackageChildAmount[];
};

export function PackagePriceGroupCard({
    groupId,
    groupName,
    rows,
    showChildAmounts,
    ageGroups,
    currency,
    onAdd,
    onUpdate,
    onUpdateChild,
    onRemove,
}: {
    groupId: number | null;
    groupName: string;
    rows: { row: PackagePriceRow; idx: number }[];
    showChildAmounts: boolean;
    ageGroups: PackageAgeGroup[];
    currency: string;
    onAdd: (unitTypeId: number | null) => void;
    onUpdate: (index: number, patch: Partial<PackagePriceRow>) => void;
    onUpdateChild: (index: number, ageGroupId: number, amount: string) => void;
    onRemove: (index: number) => void;
}) {
    return (
        <Card>
            <CardHeader className="flex flex-row items-center justify-between gap-2">
                <CardTitle>{groupName}</CardTitle>
                <Button type="button" size="sm" variant="outline" onClick={() => onAdd(groupId)}>
                    Add season price
                </Button>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                {rows.length === 0 && <p className="text-sm text-muted-foreground">No package prices set yet.</p>}
                {rows.map(({ row, idx }) => (
                    <div key={idx} className="grid gap-3 rounded-md border p-4 sm:grid-cols-5">
                        <Label className="grid gap-1.5">
                            Arrival from
                            <Input
                                type="date"
                                value={row.arrival_from}
                                onChange={(e) => onUpdate(idx, { arrival_from: e.target.value })}
                                required
                            />
                        </Label>
                        <Label className="grid gap-1.5">
                            Arrival to
                            <Input
                                type="date"
                                value={row.arrival_to}
                                onChange={(e) => onUpdate(idx, { arrival_to: e.target.value })}
                                required
                            />
                        </Label>
                        <Label className="grid gap-1.5">
                            Min pax
                            <Input
                                type="number"
                                min={1}
                                value={row.min_pax ?? ''}
                                onChange={(e) =>
                                    onUpdate(idx, { min_pax: e.target.value ? Number(e.target.value) : null })
                                }
                            />
                        </Label>
                        <Label className="grid gap-1.5">
                            Max pax
                            <Input
                                type="number"
                                min={1}
                                value={row.max_pax ?? ''}
                                onChange={(e) =>
                                    onUpdate(idx, { max_pax: e.target.value ? Number(e.target.value) : null })
                                }
                            />
                        </Label>
                        <Label className="grid gap-1.5">
                            Amount ({currency})
                            <Input
                                type="number"
                                min={0}
                                step="0.01"
                                value={row.amount}
                                onChange={(e) => onUpdate(idx, { amount: e.target.value })}
                                required
                            />
                        </Label>
                        {showChildAmounts && ageGroups.length > 0 && (
                            <div className="grid gap-3 sm:col-span-5 sm:grid-cols-3">
                                {ageGroups.map((ag) => {
                                    const found = row.child_amounts.find((c) => c.age_group_id === ag.id);
                                    return (
                                        <Label key={ag.id} className="grid gap-1.5">
                                            {ag.label} ({ag.min_age}–{ag.max_age}) ({currency})
                                            <Input
                                                type="number"
                                                min={0}
                                                step="0.01"
                                                placeholder="Follow plan rule"
                                                value={found?.amount ?? ''}
                                                onChange={(e) => onUpdateChild(idx, ag.id, e.target.value)}
                                            />
                                        </Label>
                                    );
                                })}
                            </div>
                        )}
                        <div className="sm:col-span-5">
                            <Button type="button" size="sm" variant="ghost" onClick={() => onRemove(idx)}>
                                Remove
                            </Button>
                        </div>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
