import { Head, Link } from '@inertiajs/react';
import { StayLeg } from '@/components/pms/transport/stay-leg';
import { buttonVariants } from '@/components/ui/button';
import { AppLayout } from '@/layouts/app-layout';
import type { LegSlot, RouteRow } from '@/types/transport';

export default function Transport({
    reference,
    stayUrl,
    slots,
    routes,
}: {
    reference: string;
    stayUrl: string;
    slots: LegSlot[];
    routes: RouteRow[] | null;
}) {
    return (
        <AppLayout title={reference + ' · Transport'}>
            <Head title={reference + ' · Transport'} />
            <div className="flex flex-col gap-4">
                <div>
                    <Link href={stayUrl} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                        Back to reservation
                    </Link>
                </div>
                <div className="grid gap-4 md:grid-cols-2">
                    {slots.map((slot) => (
                        <StayLeg key={slot.mode + slot.direction} slot={slot} routes={routes ?? []} stayUrl={stayUrl} />
                    ))}
                </div>
                {slots.length === 0 && (
                    <p className="text-sm text-muted-foreground">There are no transport trips for this stay.</p>
                )}
            </div>
        </AppLayout>
    );
}
