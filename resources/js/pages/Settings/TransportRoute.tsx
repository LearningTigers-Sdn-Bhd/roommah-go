import { Head, Link } from '@inertiajs/react';
import { DepartureList } from '@/components/pms/transport/departure-list';
import { RouteEditor } from '@/components/pms/transport/route-editor';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { buttonVariants } from '@/components/ui/button';
import { AppLayout } from '@/layouts/app-layout';
import type { CrewMember, Departure, Fare, Option, Route, Vehicle } from '@/types/transport';

type Props = {
    route: Route;
    base: string;
    modes: Option[];
    directions: Option[];
    fares: Fare[];
    vehicles: Vehicle[];
    departures?: Departure[];
    crew?: CrewMember[];
};

export default function TransportRoute({ route, base, modes, directions, fares, vehicles, departures, crew }: Props) {
    const url = base + '/' + route.id;
    return (
        <AppLayout title={route.name}>
            <Head title={route.name} />
            <div className="flex flex-col gap-4">
                <div>
                    <Link href={base} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                        Transportation routes
                    </Link>
                </div>
                <Card>
                    <CardHeader>
                        <CardTitle>Route details</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <RouteEditor
                            url={url}
                            route={route}
                            modes={modes}
                            fares={fares ?? []}
                            vehicles={vehicles ?? []}
                        />
                    </CardContent>
                </Card>
                {route.mode === 'boat' && (
                    <DepartureList
                        url={url + '/departures'}
                        rows={departures ?? []}
                        directions={directions}
                        fares={fares ?? []}
                        vehicles={vehicles ?? []}
                        crew={crew ?? []}
                    />
                )}
            </div>
        </AppLayout>
    );
}
