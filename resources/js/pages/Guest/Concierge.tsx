import { Head } from '@inertiajs/react';

import { AssistantChat } from '@/components/pms/ai-assistant/assistant-chat';
import { ConciergeFolioSummary, type ConciergeFolio } from '@/components/pms/concierge/folio-summary';
import { ConciergeStayActions, type StayActions } from '@/components/pms/concierge/stay-actions';
import type { Choice } from '@/components/pms/guest-requests/fields';
import { GuestRequestIntake } from '@/components/pms/guest-requests/guest-intake';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { GuestLayout } from '@/layouts/guest-layout';
import type { BadgeData } from '@/types/pms';

type ConciergeProps = {
    actions: StayActions;
    chatUrl?: string;
    requestUrl?: string;
    requestTypes?: Choice[];
    concierge: {
        propertyName: string;
        propertyAddress: string;
        propertyAbout: string | null;
        contactPhone: string | null;
        contactEmail: string | null;
        checkInTime: string;
        checkOutTime: string;
        timeZone: string;
        welcomeMessage: string | null;
        arrivalInstructions: string | null;
        departureInstructions: string | null;
        houseRules: string;
        houseRuleItems: string[] | null;
        emergencyContact: string | null;
        isActiveStay: boolean;
        isCheckedOut: boolean;
        stay: {
            reference: string;
            shortCode: string | null;
            guestName: string;
            unitName: string;
            unitTypeName: string;
            arrivalDate: string;
            departureDate: string;
            nights: number;
            adults: number;
            children: number;
            status: BadgeData;
        };
        doorCode: {
            status: 'active' | 'pending' | 'failed' | 'none';
            code?: string;
            window?: string;
            message?: string;
        };
        wifiNetworks: {
            id: number;
            ssid: string;
            password?: string | null;
            note?: string | null;
            isMain: boolean;
        }[];
        folio: ConciergeFolio;
        links: { preCheckIn?: string; registrationCard?: string };
    };
};

export default function GuestConcierge({ concierge, chatUrl, requestUrl, requestTypes, actions }: ConciergeProps) {
    const { stay, doorCode, wifiNetworks, folio, links } = concierge;

    return (
        <GuestLayout propertyName={concierge.propertyName} subtitle="Your stay">
            <Head title={`Your stay · ${concierge.propertyName}`} />
            {chatUrl && (
                <div className="flex justify-end">
                    <AssistantChat
                        url={chatUrl}
                        requestHref={requestUrl && requestTypes ? '#guest-requests' : undefined}
                        contact={
                            concierge.contactEmail
                                ? `mailto:${concierge.contactEmail}`
                                : concierge.contactPhone
                                  ? `tel:${concierge.contactPhone}`
                                  : undefined
                        }
                    />
                </div>
            )}

            <Card>
                <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-2">
                    <div className="flex flex-col gap-1">
                        <CardTitle>{stay.guestName ? `Welcome, ${stay.guestName}` : 'Your stay details'}</CardTitle>
                        <CardDescription className="tabular-nums">
                            {stay.reference}
                            {stay.shortCode ? ` · ${stay.shortCode}` : ''}
                            {stay.unitName ? ` · ${stay.unitName}` : stay.unitTypeName ? ` · ${stay.unitTypeName}` : ''}
                        </CardDescription>
                    </div>
                    <StatusBadge badge={stay.status} />
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    {concierge.isCheckedOut && (
                        <div className="rounded-lg border bg-muted/40 px-4 py-3 text-sm text-muted-foreground">
                            Your stay has ended. Door access codes and Wi-Fi details are no longer displayed.
                        </div>
                    )}
                    {concierge.welcomeMessage && !concierge.isCheckedOut && (
                        <p className="whitespace-pre-line text-sm">{concierge.welcomeMessage}</p>
                    )}
                    <div className="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
                        <div className="flex flex-col gap-0.5">
                            <span className="text-xs text-muted-foreground">Check-in</span>
                            <span className="font-medium tabular-nums">{stay.arrivalDate}</span>
                            <span className="text-xs tabular-nums text-muted-foreground">
                                From {concierge.checkInTime}
                            </span>
                        </div>
                        <div className="flex flex-col gap-0.5">
                            <span className="text-xs text-muted-foreground">Check-out</span>
                            <span className="font-medium tabular-nums">{stay.departureDate}</span>
                            <span className="text-xs tabular-nums text-muted-foreground">
                                By {concierge.checkOutTime}
                            </span>
                        </div>
                        <div className="flex flex-col gap-0.5">
                            <span className="text-xs text-muted-foreground">Nights</span>
                            <span className="font-medium tabular-nums">{stay.nights}</span>
                        </div>
                        <div className="flex flex-col gap-0.5">
                            <span className="text-xs text-muted-foreground">Guests</span>
                            <span className="font-medium tabular-nums">
                                {stay.adults} adult{stay.adults === 1 ? '' : 's'}
                                {stay.children > 0 ? `, ${stay.children} child` : ''}
                            </span>
                        </div>
                    </div>
                    {concierge.isActiveStay && (links.preCheckIn || links.registrationCard) && (
                        <div className="flex flex-wrap gap-2 pt-1">
                            {links.preCheckIn && (
                                <a
                                    href={links.preCheckIn}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Pre-check-in details
                                </a>
                            )}
                            {links.registrationCard && (
                                <a
                                    href={links.registrationCard}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Registration card
                                </a>
                            )}
                        </div>
                    )}
                </CardContent>
            </Card>

            {concierge.isActiveStay && doorCode.status !== 'none' && (
                <Card>
                    <CardHeader>
                        <CardTitle>Door access code</CardTitle>
                        <CardDescription>Valid for your stay ({concierge.timeZone}).</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2">
                        {doorCode.status === 'active' && doorCode.code ? (
                            <>
                                <p className="font-mono text-2xl font-semibold tracking-widest tabular-nums">
                                    {doorCode.code}
                                </p>
                                {doorCode.window && (
                                    <p className="text-xs tabular-nums text-muted-foreground">
                                        Active: {doorCode.window}
                                    </p>
                                )}
                            </>
                        ) : (
                            <p className="text-sm text-muted-foreground">{doorCode.message}</p>
                        )}
                    </CardContent>
                </Card>
            )}

            {concierge.isActiveStay && wifiNetworks.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Wi-Fi</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3">
                        {wifiNetworks.map((net) => (
                            <div key={net.id} className="flex flex-col gap-1 rounded-md border p-3">
                                <div className="flex items-center gap-2">
                                    <span className="font-medium">{net.ssid}</span>
                                    {net.isMain && <Badge variant="secondary">Main</Badge>}
                                </div>
                                {net.password && (
                                    <span className="font-mono text-sm tabular-nums text-muted-foreground">
                                        Password: {net.password}
                                    </span>
                                )}
                                {net.note && <span className="text-xs text-muted-foreground">{net.note}</span>}
                            </div>
                        ))}
                    </CardContent>
                </Card>
            )}

            {(concierge.houseRules || concierge.arrivalInstructions || concierge.departureInstructions) && (
                <Card>
                    <CardHeader>
                        <CardTitle>House rules and guide</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4 text-sm">
                        {concierge.arrivalInstructions && concierge.isActiveStay && (
                            <div className="flex flex-col gap-1">
                                <h3 className="font-medium">Arrival instructions</h3>
                                <p className="whitespace-pre-line text-muted-foreground">
                                    {concierge.arrivalInstructions}
                                </p>
                            </div>
                        )}
                        {concierge.houseRules && (
                            <div className="flex flex-col gap-1">
                                <h3 className="font-medium">House rules</h3>
                                <p className="whitespace-pre-line text-muted-foreground">{concierge.houseRules}</p>
                                {concierge.houseRuleItems && concierge.houseRuleItems.length > 0 && (
                                    <ul className="list-disc pl-5 text-muted-foreground">
                                        {concierge.houseRuleItems.map((item) => (
                                            <li key={item}>{item}</li>
                                        ))}
                                    </ul>
                                )}
                            </div>
                        )}
                        {concierge.departureInstructions && (
                            <div className="flex flex-col gap-1">
                                <h3 className="font-medium">Check-out instructions (by {concierge.checkOutTime})</h3>
                                <p className="whitespace-pre-line text-muted-foreground">
                                    {concierge.departureInstructions}
                                </p>
                            </div>
                        )}
                    </CardContent>
                </Card>
            )}

            <ConciergeFolioSummary folio={folio} />
            <ConciergeStayActions actions={actions} currency={folio.currency} propertyName={concierge.propertyName} />

            {(concierge.propertyAddress ||
                concierge.contactPhone ||
                concierge.contactEmail ||
                concierge.emergencyContact) && (
                <Card>
                    <CardHeader>
                        <CardTitle>Host contact</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-1.5 text-sm text-muted-foreground">
                        {concierge.propertyAddress && <p>{concierge.propertyAddress}</p>}
                        {concierge.contactPhone && <p>Phone: {concierge.contactPhone}</p>}
                        {concierge.contactEmail && <p>Email: {concierge.contactEmail}</p>}
                        {concierge.emergencyContact && <p>Emergency: {concierge.emergencyContact}</p>}
                    </CardContent>
                </Card>
            )}
            {requestUrl && requestTypes && (
                <section id="guest-requests">
                    <GuestRequestIntake url={requestUrl} types={requestTypes} />
                </section>
            )}
        </GuestLayout>
    );
}
