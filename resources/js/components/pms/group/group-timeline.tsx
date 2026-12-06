import { Link } from '@inertiajs/react';

import type { GroupBooking } from '@/components/pms/group/reservation-peek';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type TimelineData = {
    property: { code: string; name: string };
    data: {
        start: string;
        dates: string[];
        units: { id: number; name: string }[];
        stays: {
            id: number;
            reference: string;
            unitId: number;
            guestName: string;
            arrivalDate: string;
            departureDate: string;
        }[];
        blocks: { unitId: number; label: string; startsOn: string; endsOn: string }[];
    };
};

export function GroupTimeline({
    timeline,
    onOpen,
}: {
    timeline: TimelineData[];
    onOpen: (stay: GroupBooking) => void;
}) {
    return timeline.map(({ property, data }) => {
        const cells = new Map(
            data.stays.flatMap((stay) =>
                data.dates
                    .filter((date) => stay.arrivalDate <= date && date < stay.departureDate)
                    .map((date) => [`${stay.unitId}/${date}`, stay] as const),
            ),
        );
        const blocks = new Map(
            data.blocks.flatMap((block) =>
                data.dates
                    .filter((date) => block.startsOn <= date && date <= block.endsOn)
                    .map((date) => [`${block.unitId}/${date}`, block.label] as const),
            ),
        );
        return (
            <section key={property.code} className="min-w-0 rounded-xl border p-3">
                <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                    <h2 className="font-semibold">{property.name}</h2>
                    <Link
                        className="text-sm text-primary underline"
                        href={`/p/${property.code}/calendar?start=${data.start}&days=${data.dates.length}`}
                    >
                        Open calendar
                    </Link>
                </div>
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead scope="col">Unit</TableHead>
                            {data.dates.map((date) => (
                                <TableHead key={date} scope="col" className="tabular-nums">
                                    {date.slice(5)}
                                </TableHead>
                            ))}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {data.units.map((unit) => (
                            <TableRow key={unit.id}>
                                <TableHead scope="row">{unit.name}</TableHead>
                                {data.dates.map((date) => {
                                    const key = `${unit.id}/${date}` as const;
                                    const stay = cells.get(key);
                                    return (
                                        <TableCell key={date}>
                                            {stay ? (
                                                <Button
                                                    size="sm"
                                                    variant="secondary"
                                                    onClick={() =>
                                                        onOpen({
                                                            id: stay.id,
                                                            propertyCode: property.code,
                                                            reference: stay.reference,
                                                        })
                                                    }
                                                >
                                                    {stay.guestName || stay.reference}
                                                </Button>
                                            ) : (
                                                blocks.get(key)
                                            )}
                                        </TableCell>
                                    );
                                })}
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </section>
        );
    });
}
