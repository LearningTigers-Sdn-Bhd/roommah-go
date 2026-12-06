import { Form, Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    stay: {
        id: number;
        reference: string;
        guestName: string;
        hasGuestEmail: boolean;
        arrivalDate: string;
        departureDate: string;
    };
    card: {
        id: number;
        number: string;
        status: BadgeData;
        isSigned: boolean;
        vehiclePlate: string | null;
        expectedArrivalTime: string | null;
        remarks: string | null;
        signerName: string | null;
        snapshot: {
            maskedId?: string;
            idDocType?: string;
            termsTitle?: string;
            signerName?: string;
            signedAt?: string;
        } | null;
    };
    guestLink: string;
    canSendLink: boolean;
    canVoid: boolean;
    sendLinkUrl: string;
    voidUrl: string;
    stayUrl: string;
};

export default function StayRegistrationCard({
    stay,
    card,
    guestLink,
    canSendLink,
    canVoid,
    sendLinkUrl,
    voidUrl,
    stayUrl,
}: Props) {
    return (
        <AppLayout
            title={`Registration card · ${stay.reference}`}
            actions={
                <>
                    {card.isSigned && (
                        <a href="?format=pdf" className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                            Download PDF
                        </a>
                    )}
                    <Link href={stayUrl} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Back to stay
                    </Link>
                </>
            }
        >
            <Head title={`Registration card · ${stay.reference}`} />

            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-2">
                    <div>
                        <CardTitle>
                            {card.number} · {stay.guestName}
                        </CardTitle>
                        <CardDescription className="tabular-nums">
                            {stay.arrivalDate} to {stay.departureDate}
                        </CardDescription>
                    </div>
                    <StatusBadge badge={card.status} />
                </CardHeader>
                <CardContent className="flex flex-col gap-4 text-sm">
                    {canSendLink && (
                        <div className="flex flex-col gap-2 rounded-md border p-3">
                            <Label htmlFor="guest_pre_check_in_link">
                                Signed guest pre-check-in link (valid 7 days)
                            </Label>
                            <Input
                                id="guest_pre_check_in_link"
                                readOnly
                                value={guestLink}
                                className="font-mono text-xs"
                            />
                            {stay.hasGuestEmail && (
                                <Form action={sendLinkUrl} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="send_email" value="true" />
                                            <Button type="submit" size="sm" loading={processing}>
                                                Email pre-check-in link to guest
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    )}

                    {card.isSigned && card.snapshot ? (
                        <div className="flex flex-col gap-1 rounded-md border p-3">
                            <div>Signed by: {card.snapshot.signerName}</div>
                            {card.snapshot.maskedId && (
                                <div>
                                    ID: {card.snapshot.idDocType} {card.snapshot.maskedId}
                                </div>
                            )}
                            <div className="text-xs text-muted-foreground tabular-nums">
                                Signed at: {card.snapshot.signedAt}
                            </div>
                        </div>
                    ) : (
                        <div className="text-muted-foreground">
                            Waiting for guest signature. Vehicle plate: {card.vehiclePlate ?? 'None'} · Expected
                            arrival: {card.expectedArrivalTime ?? 'Not set'}.
                        </div>
                    )}

                    {canVoid && card.status.value !== 'void' && (
                        <Form action={voidUrl} method="post" className="flex flex-wrap items-end gap-2 border-t pt-4">
                            {({ processing, errors }) => (
                                <>
                                    <div className="flex flex-1 flex-col gap-1">
                                        <Label htmlFor="void_reason">Void reason</Label>
                                        <Input
                                            id="void_reason"
                                            name="reason"
                                            placeholder="Guest details corrected"
                                            required
                                        />
                                        {errors.reason && <p className="text-xs text-destructive">{errors.reason}</p>}
                                    </div>
                                    <Button type="submit" size="sm" variant="destructive" loading={processing}>
                                        Void card
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
