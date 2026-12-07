import { Head } from '@inertiajs/react';

import { GuestTaxDetails, type GuestTaxProps } from '@/components/pms/einvoice/guest-tax-details';
import type { GuestMatch } from '@/components/pms/stays/booking-guest-fields';
import { GuestDuplicates } from '@/components/pms/stays/guest-duplicates';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

interface GuestDetail {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    is_vip: boolean;
    blacklisted_at: string | null;
    blacklist_reason: string | null;
    anonymized_at: string | null;
}

export default function GuestShow({
    guest,
    taxDetails,
    matches = [],
    guestsUrl,
    canMerge,
}: {
    guest: GuestDetail;
    taxDetails?: GuestTaxProps;
    matches?: GuestMatch[];
    guestsUrl: string;
    canMerge: boolean;
}) {
    return (
        <AppLayout title={guest.name}>
            <Head title={guest.name} />
            <Card className="max-w-xl">
                <CardHeader className="flex flex-row items-start justify-between gap-4">
                    <div>
                        <CardTitle>{guest.name}</CardTitle>
                        <CardDescription>{guest.email ?? 'No email'}</CardDescription>
                    </div>
                    <div className="flex gap-1.5">
                        {guest.is_vip && <Badge variant="info">VIP</Badge>}
                        {guest.blacklisted_at && <Badge variant="error">Blacklisted</Badge>}
                        {guest.anonymized_at && <Badge variant="secondary">Archived</Badge>}
                    </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-2 text-sm">
                    <p>Phone: {guest.phone ?? '—'}</p>
                    {guest.blacklist_reason && (
                        <p className="text-destructive-foreground">Blacklist reason: {guest.blacklist_reason}</p>
                    )}
                </CardContent>
            </Card>
            {taxDetails && <GuestTaxDetails {...taxDetails} />}
            <GuestDuplicates guestId={guest.id} matches={matches} guestsUrl={guestsUrl} canMerge={canMerge} />
        </AppLayout>
    );
}
