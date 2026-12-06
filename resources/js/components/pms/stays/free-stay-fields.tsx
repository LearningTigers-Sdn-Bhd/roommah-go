import { useState } from 'react';

import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type StayOwnerOption = { id: number; unitId: number; name: string };

export function FreeStayFields({
    unit,
    kinds,
    owners,
    error,
}: {
    unit: string;
    kinds: EnumOption[];
    owners: StayOwnerOption[];
    error?: string;
}) {
    const [kind, setKind] = useState('standard');
    const ownerItems = owners
        .filter((o) => String(o.unitId) === unit)
        .map((o) => ({ value: String(o.id), label: o.name }));
    return (
        <div className="grid gap-4 sm:grid-cols-2">
            <div className="grid gap-1.5">
                <Label htmlFor="stay-kind">Stay type</Label>
                <Select
                    name="free_stay_kind"
                    value={kind}
                    onValueChange={(value) => setKind(value ?? 'standard')}
                    items={kinds}
                >
                    <SelectTrigger id="stay-kind">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectPopup>
                        {kinds.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            {kind === 'owner_use' && (
                <div className="grid gap-1.5">
                    <Label htmlFor="stay-owner">Owner using the unit</Label>
                    <Select key={unit} name="owner_use_owner_id" required items={ownerItems}>
                        <SelectTrigger id="stay-owner">
                            <SelectValue placeholder={unit ? 'Choose an owner' : 'Select a unit first'} />
                        </SelectTrigger>
                        <SelectPopup>
                            {ownerItems.map((item) => (
                                <SelectItem key={item.value} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                </div>
            )}
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}
