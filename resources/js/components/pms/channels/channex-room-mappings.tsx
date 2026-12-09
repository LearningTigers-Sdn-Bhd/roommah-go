import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export type RoomMapping = {
    name: string;
    externalId: string;
    rates: { id: number; name: string; externalId: string }[];
};

export function ChannexRoomMappings({ rooms }: { rooms: RoomMapping[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>On Channex</CardTitle>
            </CardHeader>
            <CardContent>
                {rooms.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        Sync the property to Channex to see room types and rates.
                    </p>
                ) : (
                    <ul className="divide-y rounded-lg border">
                        {rooms.map((room) => (
                            <li key={room.externalId} className="px-4 py-3 text-sm">
                                <details>
                                    <summary className="cursor-pointer font-medium">
                                        {room.name}{' '}
                                        <span className="font-mono text-xs text-muted-foreground">
                                            {room.externalId}
                                        </span>
                                    </summary>
                                    {room.rates.length ? (
                                        <ul className="mt-2 flex flex-col gap-1 pl-4">
                                            {room.rates.map((rate) => (
                                                <li key={rate.id}>
                                                    {rate.name}{' '}
                                                    <span className="font-mono text-xs text-muted-foreground">
                                                        {rate.externalId}
                                                    </span>
                                                </li>
                                            ))}
                                        </ul>
                                    ) : (
                                        <p className="mt-2 text-muted-foreground">No mapped rate plans.</p>
                                    )}
                                </details>
                            </li>
                        ))}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
}
