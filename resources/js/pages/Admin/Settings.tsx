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
                    <Form action={updateUrl} method="put" className="flex flex-col gap-5">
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
