import { Form } from '@inertiajs/react';
import { Share2 } from 'lucide-react';

import { ChannelMappingForm, type OTAMapping } from './channel-mapping-form';
import type { RoomMapping } from './channex-room-mappings';

import { PropertyStatusDot } from '@/components/pms/admin/property-status-dot';
import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';
import { Button } from '@/components/ui/button';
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

    const blocked = (conn: ChannelConnectionRow) =>
        Boolean(disabledReason) ||
        Boolean(roomMappings && !conn.isActive && !otaMappings?.some((row) => row.channel_connection_id === conn.id));
    return (
        <PageSection
            title="Connected channels"
            note={
                roomMappings
                    ? 'Connect the channel, map its room and rate codes, then activate it.'
                    : 'Airbnb, Booking.com, Agoda, Expedia and Hostelworld, through Channex.'
            }
        >
            {connections.length === 0 ? (
                <EmptyState
                    icon={Share2}
                    title="No channels connected yet"
                    description="Connect a channel below. Once it is mapped and activated, its bookings arrive here and availability and rates are sent back."
                />
            ) : (
                <ul className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                    {connections.map((conn) => (
                        <li key={conn.id} className="grid gap-3 px-4 py-3.5 sm:px-5">
                            <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
                                <span
                                    aria-hidden
                                    className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary"
                                >
                                    <Share2 className="size-4.5" />
                                </span>
                                <div className="grid min-w-0 flex-1 gap-0.5">
                                    <span className="font-medium">{conn.otaName}</span>
                                    <span className="text-xs text-muted-foreground tabular-nums">
                                        {conn.airbnbListingId
                                            ? `Airbnb listing ${conn.airbnbListingId}`
                                            : conn.externalHotelId
                                              ? `Hotel ID ${conn.externalHotelId}`
                                              : conn.channexCode}
                                    </span>
                                </div>
                                <PropertyStatusDot badge={conn.status} />
                                {canManage && (
                                    <Form action={conn.activationUrl} method={conn.isActive ? 'delete' : 'post'}>
                                        {({ processing, errors }) => (
                                            <div className="grid justify-items-end gap-1">
                                                <Button
                                                    type="submit"
                                                    size="lg"
                                                    className="sm:h-10"
                                                    variant={conn.isActive ? 'outline' : 'default'}
                                                    disabled={blocked(conn)}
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
                                            </div>
                                        )}
                                    </Form>
                                )}
                            </div>
                            {roomMappings && canManage && !disabledReason && (
                                <ChannelMappingForm
                                    action={conn.mappingsUrl}
                                    rooms={roomMappings}
                                    saved={otaMappings?.filter((row) => row.channel_connection_id === conn.id) ?? []}
                                />
                            )}
                        </li>
                    ))}
                </ul>
            )}

            {canManage && (
                <Form
                    action={connectUrl}
                    method="post"
                    className="grid gap-4 rounded-xl border bg-card p-4 shadow-xs/5 sm:grid-cols-3 sm:p-5"
                >
                    {({ processing, errors }) => (
                        <>
                            <h3 className="font-medium sm:col-span-3">Connect a channel</h3>
                            <div className="flex flex-col gap-1.5">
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
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="external_hotel_id">OTA hotel ID (optional)</Label>
                                <Input id="external_hotel_id" name="external_hotel_id" placeholder="123456" />
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor="airbnb_listing_id">Airbnb listing ID (Airbnb)</Label>
                                <Input id="airbnb_listing_id" name="airbnb_listing_id" placeholder="987654321" />
                            </div>
                            <div className="flex justify-end sm:col-span-3">
                                <Button
                                    type="submit"
                                    size="lg"
                                    className="sm:h-10"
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
        </PageSection>
    );
}
