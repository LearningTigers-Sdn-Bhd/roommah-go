import { useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

import type { RoomMapping } from './channex-room-mappings';

export type OTAMapping = {
    id: number;
    channel_connection_id: number;
    channel_rate_plan_mapping_id: number;
    occupancy: number;
    ota_room_code: string;
    ota_rate_code: string;
    is_primary: boolean;
};

export function ChannelMappingForm({
    action,
    rooms,
    saved,
}: {
    action: string;
    rooms: RoomMapping[];
    saved: OTAMapping[];
}) {
    const plans = rooms.flatMap((room) =>
        room.rates.map((rate) => ({
            value: rate.id,
            label: `${room.name} · ${rate.name}`,
        })),
    );
    const nextID = useRef(0);
    const [open, setOpen] = useState(false);
    const form = useForm({
        mappings: saved.map((row) => ({ ...row, rate_plan_mapping_id: row.channel_rate_plan_mapping_id })),
    });
    const rows = form.data.mappings;
    function add() {
        const id = --nextID.current;
        form.setData('mappings', [
            ...rows,
            {
                id,
                channel_connection_id: 0,
                channel_rate_plan_mapping_id: 0,
                rate_plan_mapping_id: plans[0].value,
                occupancy: 1,
                ota_room_code: '',
                ota_rate_code: '',
                is_primary: false,
            },
        ]);
    }
    function update(id: number, item: Partial<(typeof rows)[number]>) {
        form.setData(
            'mappings',
            rows.map((row) => (row.id === id ? { ...row, ...item } : row)),
        );
    }
    return (
        <div className="w-full">
            <Button
                size="sm"
                variant="outline"
                onClick={() => setOpen(!open)}
                disabled={!plans.length}
                aria-expanded={open}
            >
                {open ? 'Hide mappings' : 'Map OTA rates'}
            </Button>
            {open && (
                <form
                    className="mt-3 flex flex-col gap-4"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.put(action, { preserveScroll: true, onSuccess: () => setOpen(false) });
                    }}
                >
                    {rows.map((row) => (
                        <fieldset key={row.id} className="grid gap-3 rounded-lg border p-3 sm:grid-cols-2">
                            <div className="flex flex-col gap-1">
                                <Label>Room and rate plan</Label>
                                <Select
                                    items={plans}
                                    value={row.rate_plan_mapping_id}
                                    onValueChange={(value) => {
                                        if (value) update(row.id, { rate_plan_mapping_id: value });
                                    }}
                                >
                                    <SelectTrigger aria-label="Room and rate plan">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {plans.map((plan) => (
                                            <SelectItem key={plan.value} value={plan.value}>
                                                {plan.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <Label className="flex flex-col items-start gap-1">
                                OTA room code
                                <Input
                                    required
                                    maxLength={120}
                                    value={row.ota_room_code}
                                    onChange={(event) => update(row.id, { ota_room_code: event.target.value })}
                                />
                            </Label>
                            <Label className="flex flex-col items-start gap-1">
                                OTA rate code
                                <Input
                                    required
                                    maxLength={120}
                                    value={row.ota_rate_code}
                                    onChange={(event) => update(row.id, { ota_rate_code: event.target.value })}
                                />
                            </Label>
                            <Label className="flex flex-col items-start gap-1">
                                Occupancy
                                <Input
                                    required
                                    type="number"
                                    min={1}
                                    max={99}
                                    value={row.occupancy}
                                    onChange={(event) => update(row.id, { occupancy: event.target.valueAsNumber })}
                                />
                            </Label>
                            <Label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={row.is_primary}
                                    onChange={(event) => update(row.id, { is_primary: event.target.checked })}
                                />
                                Primary occupancy
                            </Label>
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                onClick={() =>
                                    form.setData(
                                        'mappings',
                                        rows.filter((item) => item.id !== row.id),
                                    )
                                }
                            >
                                Remove row
                            </Button>
                        </fieldset>
                    ))}
                    {form.errors.mappings && (
                        <p role="alert" className="text-sm text-destructive">
                            {form.errors.mappings}
                        </p>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <Button type="button" size="sm" variant="outline" onClick={add}>
                            Add mapping
                        </Button>
                        <Button type="submit" size="sm" loading={form.processing} disabled={!rows.length}>
                            Save mappings
                        </Button>
                    </div>
                </form>
            )}
        </div>
    );
}
