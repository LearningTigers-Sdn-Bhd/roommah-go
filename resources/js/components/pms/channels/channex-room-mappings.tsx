import { BedDouble } from 'lucide-react';

import { EmptyState } from '@/components/pms/empty-state';
import { PageSection } from '@/components/pms/page-section';

export type RoomMapping = {
    name: string;
    externalId: string;
    rates: { id: number; name: string; externalId: string }[];
};

export function ChannexRoomMappings({ rooms }: { rooms: RoomMapping[] }) {
    return (
        <PageSection title="On Channex" note="The room types and rates Channex knows about for this property.">
            {rooms.length === 0 ? (
                <EmptyState
                    icon={BedDouble}
                    title="Nothing on Channex yet"
                    description="Use Sync structure above to send this property's room types and rates to Channex. They appear here afterwards."
                />
            ) : (
                <ul className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
                    {rooms.map((room) => (
                        <li key={room.externalId} className="px-4 py-3.5 text-sm sm:px-5">
                            <details className="group">
                                <summary className="flex cursor-pointer list-none items-center justify-between gap-3 font-medium">
                                    <span>{room.name}</span>
                                    <span className="font-mono text-xs font-normal text-muted-foreground">
                                        {room.externalId} · {room.rates.length}{' '}
                                        {room.rates.length === 1 ? 'rate' : 'rates'}
                                    </span>
                                </summary>
                                {room.rates.length ? (
                                    <ul className="mt-3 grid gap-2 border-l pl-4">
                                        {room.rates.map((rate) => (
                                            <li key={rate.id} className="flex justify-between gap-3">
                                                {rate.name}
                                                <span className="font-mono text-xs text-muted-foreground">
                                                    {rate.externalId}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                ) : (
                                    <p className="mt-3 text-muted-foreground">No mapped rate plans.</p>
                                )}
                            </details>
                        </li>
                    ))}
                </ul>
            )}
        </PageSection>
    );
}
