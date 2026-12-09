import { Form } from '@inertiajs/react';

import { ChannelMappingForm, type OTAMapping } from './channel-mapping-form';
import type { RoomMapping } from './channex-room-mappings';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { BadgeData } from '@/types/pms';

export type ChannelConnectionRow = {
    id: number;
    otaCode: string;
    otaName: string;
    channexCode: string;
    externalHotelId: string | null;
    airbnbListingId: string | null;
    status: BadgeData;
    isActive: boolean;
    mappingsUrl: string;
    activationUrl: string;
};

export type OTAOption = {
    code: string;
    name: string;
    channexCode: string;
};

type Props = {
    connections: ChannelConnectionRow[];
    otaOptions: OTAOption[];
    connectUrl: string;
    canManage: boolean;
    disabledReason: string | null;
    roomMappings?: RoomMapping[];
    otaMappings?: OTAMapping[];
};

export function ChannelConnectionsCard({
    connections,
    otaOptions,
    connectUrl,
    canManage,
    disabledReason,
    roomMappings,
    otaMappings,
}: Props) {
    const selectItems = otaOptions.map((o) => ({ value: o.code, label: o.name }));

    return (
        <Card>
            <CardHeader>
                <CardTitle>Connected OTAs</CardTitle>
                <CardDescription>
                    {roomMappings
                        ? 'Connect the OTA, map its room and rate codes, then activate.'
                        : 'Airbnb, Booking.com, Agoda, Expedia, and Hostelworld connections via Channex.'}
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-5">
                {connections.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No OTA channels connected yet.</p>
                ) : (
                    <ul className="divide-y rounded-lg border">
                        {connections.map((conn) => (
                            <li key={conn.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                                <div className="flex flex-col gap-0.5">
                                    <div className="flex items-center gap-2">
                                        <span className="font-medium">{conn.otaName}</span>
                                        <StatusBadge badge={conn.status} />
                                    </div>
                                    <span className="text-xs text-muted-foreground tabular-nums">
                                        {conn.airbnbListingId
                                            ? `Airbnb listing ${conn.airbnbListingId}`
                                            : conn.externalHotelId
                                              ? `Hotel ID ${conn.externalHotelId}`
                                              : conn.channexCode}
                                    </span>
                                </div>
                                {canManage && (
                                    <Form action={conn.activationUrl} method={conn.isActive ? 'delete' : 'post'}>
                                        {({ processing, errors }) => (
                                            <>
                                                <Button
                                                    type="submit"
                                                    size="sm"
                                                    variant={conn.isActive ? 'outline' : 'default'}
                                                    disabled={
                                                        Boolean(disabledReason) ||
                                                        Boolean(
                                                            roomMappings &&
                                                            !conn.isActive &&
                                                            !otaMappings?.some(
                                                                (row) => row.channel_connection_id === conn.id,
                                                            ),
                                                        )
                                                    }
                                                    title={disabledReason ?? undefined}
                                                    loading={processing}
                                                >
                                                    {conn.isActive ? 'Pause' : 'Activate'}
                                                </Button>
                                                {errors.connection && (
                                                    <p role="alert" className="text-xs text-destructive">
                                                        {errors.connection}
                                                    </p>
                                                )}
                                            </>
                                        )}
                                    </Form>
                                )}
                                {roomMappings && canManage && !disabledReason && (
                                    <ChannelMappingForm
                                        action={conn.mappingsUrl}
                                        rooms={roomMappings}
                                        saved={
                                            otaMappings?.filter((row) => row.channel_connection_id === conn.id) ?? []
                                        }
                                    />
                                )}
                            </li>
                        ))}
                    </ul>
                )}

                {canManage && (
                    <Form action={connectUrl} method="post" className="grid gap-3 rounded-lg border p-4 sm:grid-cols-3">
                        {({ processing, errors }) => (
                            <>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="ota_code">Channel</Label>
                                    <Select name="ota_code" items={selectItems} defaultValue={selectItems[0]?.value}>
                                        <SelectTrigger id="ota_code">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {selectItems.map((opt) => (
                                                <SelectItem key={opt.value} value={opt.value}>
                                                    {opt.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    {errors.ota_code && <p className="text-xs text-destructive">{errors.ota_code}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="external_hotel_id">OTA hotel ID (optional)</Label>
                                    <Input id="external_hotel_id" name="external_hotel_id" placeholder="123456" />
                                </div>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="airbnb_listing_id">Airbnb listing ID (Airbnb)</Label>
                                    <Input id="airbnb_listing_id" name="airbnb_listing_id" placeholder="987654321" />
                                </div>
                                <div className="flex justify-end sm:col-span-3">
                                    <Button
                                        type="submit"
                                        disabled={Boolean(disabledReason)}
                                        title={disabledReason ?? undefined}
                                        loading={processing}
                                    >
                                        Connect channel
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}
