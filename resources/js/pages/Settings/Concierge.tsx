import { Form, Head } from '@inertiajs/react';

import { WifiNetworksCard, type StaffWifiNetwork } from '@/components/pms/concierge/wifi-networks-card';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type ConciergeSettingsProps = {
    settings: {
        walkInEnabled: boolean;
        refundRequestsEnabled: boolean;
        testPaymentsEnabled: boolean;
        securityDepositAmount: string;
        welcomeMessage: string | null;
        arrivalInstructions: string | null;
        departureInstructions: string | null;
        houseRules: string | null;
        emergencyContact: string | null;
    };
    wifiNetworks: StaffWifiNetwork[];
    urls: {
        updateSettings: string;
        storeWifi: string;
    };
};

export default function ConciergeSettings({ settings, wifiNetworks, urls }: ConciergeSettingsProps) {
    return (
        <AppLayout title="Concierge guest page">
            <Head title="Concierge settings" />
            <div className="flex max-w-3xl flex-col gap-6">
                <Card>
                    <CardHeader>
                        <CardTitle>Guest stay guide</CardTitle>
                        <CardDescription>
                            Shown to guests on their signed stay page alongside their door code, check-out time, and
                            folio balance.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Form
                            action={urls.updateSettings}
                            method="put"
                            className="flex flex-col gap-4"
                            transform={(data) => ({
                                ...data,
                                walk_in_enabled: data.walk_in_enabled === 'true',
                                refund_requests_enabled: data.refund_requests_enabled === 'true',
                                test_payments_enabled: data.test_payments_enabled === 'true',
                            })}
                        >
                            {({ processing, errors }) => (
                                <>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="welcome_message">Welcome message</Label>
                                        <textarea
                                            id="welcome_message"
                                            name="welcome_message"
                                            rows={3}
                                            defaultValue={settings.welcomeMessage ?? ''}
                                            className="rounded-md border bg-background px-3 py-2 text-sm"
                                            placeholder="Welcome to our home! Everything you need for your stay is below."
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="arrival_instructions">Arrival instructions</Label>
                                        <textarea
                                            id="arrival_instructions"
                                            name="arrival_instructions"
                                            rows={3}
                                            defaultValue={settings.arrivalInstructions ?? ''}
                                            className="rounded-md border bg-background px-3 py-2 text-sm"
                                            placeholder="Parking bay, building lift access, and where to find the keypad."
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="house_rules">
                                            House rules (leave blank to use registration card terms)
                                        </Label>
                                        <textarea
                                            id="house_rules"
                                            name="house_rules"
                                            rows={4}
                                            defaultValue={settings.houseRules ?? ''}
                                            className="rounded-md border bg-background px-3 py-2 text-sm"
                                            placeholder="Quiet hours after 10:00 PM, no smoking indoors, remove shoes at the entrance."
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="departure_instructions">Check-out instructions</Label>
                                        <textarea
                                            id="departure_instructions"
                                            name="departure_instructions"
                                            rows={3}
                                            defaultValue={settings.departureInstructions ?? ''}
                                            className="rounded-md border bg-background px-3 py-2 text-sm"
                                            placeholder="Switch off air-conditioning, pull the door shut to lock, and message us when leaving."
                                        />
                                    </div>
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="emergency_contact">Emergency contact</Label>
                                        <Input
                                            id="emergency_contact"
                                            name="emergency_contact"
                                            defaultValue={settings.emergencyContact ?? ''}
                                            placeholder="Host mobile +60 12-345 6789 (24/7 urgent issues)"
                                        />
                                    </div>
                                    <div className="flex flex-col gap-2 border-t pt-4">
                                        <Label className="flex items-center gap-2">
                                            <input
                                                type="checkbox"
                                                name="walk_in_enabled"
                                                value="true"
                                                defaultChecked={settings.walkInEnabled}
                                            />
                                            Offer walk-in bookings on the property guide
                                        </Label>
                                        <Label htmlFor="security_deposit_amount">
                                            Security deposit for guest check-in
                                        </Label>
                                        <Input
                                            id="security_deposit_amount"
                                            name="security_deposit_amount"
                                            type="number"
                                            min="0"
                                            step="0.01"
                                            defaultValue={settings.securityDepositAmount}
                                        />
                                        {errors.security_deposit_amount && (
                                            <p role="alert" className="text-sm text-destructive">
                                                {errors.security_deposit_amount}
                                            </p>
                                        )}
                                        <Label className="flex items-center gap-2">
                                            <input
                                                type="checkbox"
                                                name="refund_requests_enabled"
                                                value="true"
                                                defaultChecked={settings.refundRequestsEnabled}
                                            />
                                            Accept refund requests after check-out
                                        </Label>
                                        <Label className="flex items-center gap-2">
                                            <input
                                                type="checkbox"
                                                name="test_payments_enabled"
                                                value="true"
                                                defaultChecked={settings.testPaymentsEnabled}
                                            />
                                            Use Curlec test checkout for Concierge payments
                                        </Label>
                                    </div>
                                    <div>
                                        <Button type="submit" loading={processing}>
                                            Save Concierge settings
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>

                <WifiNetworksCard networks={wifiNetworks} storeUrl={urls.storeWifi} />
            </div>
        </AppLayout>
    );
}
