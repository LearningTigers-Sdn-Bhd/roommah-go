import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type PlatformSettingsData = {
    require_go_live_approval: boolean;
    media_disk: string;
    ai_booking_website_enabled: boolean;
    ai_staff_helper_enabled: boolean;
};

type Props = {
    settings: PlatformSettingsData;
    mediaDiskOptions: EnumOption[];
    updateUrl: string;
};

export default function Settings({ settings, mediaDiskOptions, updateUrl }: Props) {
    const [mediaDisk, setMediaDisk] = useState(settings.media_disk);
    const [bookingChat, setBookingChat] = useState(settings.ai_booking_website_enabled);
    const [staffHelper, setStaffHelper] = useState(settings.ai_staff_helper_enabled);

    return (
        <AppLayout title="Platform settings">
            <Head title="Platform settings" />
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Platform switches</CardTitle>
                    <CardDescription>
                        Changes apply across all properties and are recorded in the activity log.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form
                        action={updateUrl}
                        method="put"
                        transform={() => ({
                            media_disk: mediaDisk,
                            ai_booking_website_enabled: bookingChat,
                            ai_staff_helper_enabled: staffHelper,
                        })}
                        className="flex flex-col gap-5"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <Label>File storage</Label>
                                    <Select
                                        name="media_disk"
                                        items={mediaDiskOptions}
                                        value={mediaDisk}
                                        onValueChange={(v) => setMediaDisk(v ?? 'local')}
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectPopup>
                                            {mediaDiskOptions.map((opt) => (
                                                <SelectItem key={opt.value} value={opt.value}>
                                                    {opt.label}
                                                </SelectItem>
                                            ))}
                                        </SelectPopup>
                                    </Select>
                                    {errors.media_disk && (
                                        <p className="text-sm text-destructive-foreground">{errors.media_disk}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-3 border-t pt-4">
                                    <div className="flex flex-col gap-0.5">
                                        <p className="text-sm font-medium">AI assistant experimental places</p>
                                        <p className="text-xs text-muted-foreground">
                                            While off, these scopes stay hidden from property features and settings.
                                        </p>
                                    </div>
                                    <label className="flex items-start justify-between gap-4 rounded-lg border p-3">
                                        <div className="flex flex-col gap-0.5">
                                            <span className="text-sm font-medium">Booking website chat</span>
                                            <span className="text-xs text-muted-foreground">
                                                Releases the booking website scope across properties.
                                            </span>
                                        </div>
                                        <input
                                            type="checkbox"
                                            className="mt-1 size-4 shrink-0 accent-primary"
                                            checked={bookingChat}
                                            onChange={(e) => setBookingChat(e.target.checked)}
                                        />
                                    </label>
                                    <label className="flex items-start justify-between gap-4 rounded-lg border p-3">
                                        <div className="flex flex-col gap-0.5">
                                            <span className="text-sm font-medium">Staff helper (Ask Roommah)</span>
                                            <span className="text-xs text-muted-foreground">
                                                Releases the staff helper, daily numbers and how-to scopes.
                                            </span>
                                        </div>
                                        <input
                                            type="checkbox"
                                            className="mt-1 size-4 shrink-0 accent-primary"
                                            checked={staffHelper}
                                            onChange={(e) => setStaffHelper(e.target.checked)}
                                        />
                                    </label>
                                </div>

                                <div className="flex justify-end">
                                    <Button type="submit" loading={processing}>
                                        Save changes
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
