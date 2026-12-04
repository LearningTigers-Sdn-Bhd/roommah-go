import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type PreferenceRow = {
    type: string;
    label: string;
    description: string;
    mailEnabled: boolean;
    inAppEnabled: boolean;
};

type Props = {
    preferences: PreferenceRow[];
    baseUrl: string;
};

export default function SettingsNotifications({ preferences, baseUrl }: Props) {
    const form = useForm({
        preferences: preferences.map((p) => ({
            type: p.type,
            mail_enabled: p.mailEnabled,
            in_app_enabled: p.inAppEnabled,
        })),
    });

    function toggle(index: number, field: 'mail_enabled' | 'in_app_enabled') {
        const next = form.data.preferences.map((item, i) => (i === index ? { ...item, [field]: !item[field] } : item));
        form.setData('preferences', next);
    }

    return (
        <AppLayout
            title="Notification preferences"
            actions={
                <Link href={`${baseUrl}/notifications`} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                    Back to inbox
                </Link>
            }
        >
            <Head title="Notification preferences" />

            <Card>
                <CardHeader>
                    <CardTitle>Your notification channels</CardTitle>
                    <CardDescription>Choose which events email you and appear in your in-app inbox.</CardDescription>
                </CardHeader>
                <CardContent>
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.put(`${baseUrl}/settings/notifications`);
                        }}
                        className="flex flex-col gap-4"
                    >
                        <div className="divide-y">
                            {preferences.map((pref, idx) => {
                                const state = form.data.preferences[idx];
                                return (
                                    <div
                                        key={pref.type}
                                        className="flex flex-wrap items-center justify-between gap-4 py-3"
                                    >
                                        <div className="flex flex-col gap-0.5">
                                            <span className="font-medium">{pref.label}</span>
                                            <span className="text-xs text-muted-foreground">{pref.description}</span>
                                        </div>
                                        <div className="flex items-center gap-4 text-sm">
                                            <label className="flex items-center gap-2">
                                                <input
                                                    type="checkbox"
                                                    checked={state?.mail_enabled ?? true}
                                                    onChange={() => toggle(idx, 'mail_enabled')}
                                                />
                                                Email
                                            </label>
                                            <label className="flex items-center gap-2">
                                                <input
                                                    type="checkbox"
                                                    checked={state?.in_app_enabled ?? true}
                                                    onChange={() => toggle(idx, 'in_app_enabled')}
                                                />
                                                In-app
                                            </label>
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                        <div className="flex justify-end">
                            <Button type="submit" loading={form.processing}>
                                Save preferences
                            </Button>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
