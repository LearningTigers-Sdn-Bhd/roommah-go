import { Form, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export type StayPackageItem = {
    legOrder: number;
    kind: 'seller' | 'partner' | 'external';
    stayId?: number;
    propertyName: string;
    reference?: string;
    confirmationNumber?: string | null;
    arrivalDate: string;
    departureDate: string;
    status?: string;
    url?: string | null;
    canCancel: boolean;
    overlaps: boolean;
};

export type StayPackageCardProps = {
    packageGroupId: string;
    packageName: string;
    stays: StayPackageItem[];
    cancelUrl: string;
};

export type StayPackageActivityRow = {
    id: number;
    name: string;
    activity_date: string;
    starts_at: string | null;
    ends_at: string | null;
    quantity: number;
    included_in_package: boolean;
};

export function StayPackageCard({ card }: { card: StayPackageCardProps }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Package · {card.packageName}</CardTitle>
                <CardDescription>Linked stays and external hotels in this package itinerary.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
                {card.stays.map((item, idx) => (
                    <div
                        key={`${item.legOrder}-${item.stayId ?? idx}`}
                        className="flex flex-wrap items-center justify-between gap-3 rounded-md border p-3 text-sm"
                    >
                        <div className="flex flex-col gap-1">
                            <div className="flex flex-wrap items-center gap-2 font-medium">
                                <span>{item.propertyName}</span>
                                {item.reference && <span className="font-mono text-xs">{item.reference}</span>}
                                {item.confirmationNumber && (
                                    <span className="font-mono text-xs text-muted-foreground">
                                        Ref {item.confirmationNumber}
                                    </span>
                                )}
                                {item.status && <Badge variant="secondary">{item.status}</Badge>}
                                {item.overlaps && <Badge variant="warning">Dates overlap</Badge>}
                            </div>
                            <span className="tabular-nums text-muted-foreground">
                                {item.arrivalDate} → {item.departureDate}
                            </span>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            {item.url && (
                                <Link href={item.url} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                                    Open stay
                                </Link>
                            )}
                            {item.canCancel && item.stayId && (
                                <Form action={card.cancelUrl} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="linked_stay_id" value={item.stayId} />
                                            <Button
                                                type="submit"
                                                size="sm"
                                                variant="outline"
                                                loading={processing}
                                                disabled={processing}
                                            >
                                                Cancel
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}

export function StayPackageActivitiesCard({ activities }: { activities: StayPackageActivityRow[] }) {
    if (activities.length === 0) return null;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Package activities</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-2 text-sm">
                {activities.map((a) => (
                    <div key={a.id} className="flex flex-wrap items-center justify-between gap-2 rounded-md border p-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="font-medium">{a.name}</span>
                            {a.included_in_package && <Badge variant="secondary">In package</Badge>}
                        </div>
                        <span className="tabular-nums text-muted-foreground">
                            {a.activity_date}
                            {a.starts_at ? ` · ${a.starts_at}${a.ends_at ? `–${a.ends_at}` : ''}` : ''} · {a.quantity}{' '}
                            pax
                        </span>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
