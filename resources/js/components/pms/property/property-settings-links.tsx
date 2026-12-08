import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export function PropertySettingsLinks({ code, owner }: { code: string; owner: boolean }) {
    const base = `/p/${code}/settings`;
    return (
        <>
            <Link href={`${base}/age-groups`} className={buttonVariants({ variant: 'outline' })}>
                Age groups
            </Link>
            <Link href={`${base}/meal-periods`} className={buttonVariants({ variant: 'outline' })}>
                Meal periods
            </Link>
            <Link href={`${base}/printing`} className={buttonVariants({ variant: 'outline' })}>
                Printing
            </Link>
            {owner && (
                <Link href={`${base}/country`} className={buttonVariants({ variant: 'outline' })}>
                    Country
                </Link>
            )}
            <Link href={`${base}/ota-checklist`} className={buttonVariants({ variant: 'outline' })}>
                OTA checklist
            </Link>
        </>
    );
}
