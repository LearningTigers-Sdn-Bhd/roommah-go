import { Head, Link, useForm } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type PreferenceRow = {
    type: string;
    label: string;
    description: string;
    group: string;
    supportsMail: boolean;
    supportsInApp: boolean;
    canOptOutMail: boolean;
    canOptOutInApp: boolean;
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

    const groups = Array.from(new Set(preferences.map((p) => p.group)));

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
                    <CardDescription>
                        Choose which events email you and appear in your in-app inbox. Required operational alerts stay
                        enabled.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.put(`${baseUrl}/settings/notifications`);
                        }}
                        className="flex flex-col gap-6"
                    >
                        {groups.map((group) => (
                            <div key={group} className="flex flex-col gap-2">
                                <h2 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                                    {group}
                                </h2>
                                <div className="divide-y rounded-md border px-3">
                                    {preferences.map((pref, idx) => {
                                        if (pref.group !== group) {
                                            return null;
                                        }
                                        const state = form.data.preferences[idx];
                                        return (
                                            <div
                                                key={pref.type}
                                                className="flex flex-wrap items-center justify-between gap-4 py-3"
                                            >
                                                <div className="flex flex-col gap-0.5">
                                                    <span className="font-medium">{pref.label}</span>
                                                    <span className="text-xs text-muted-foreground">
                                                        {pref.description}
                                                    </span>
                                                </div>
                                                <div className="flex items-center gap-4 text-sm">
                                                    {pref.supportsMail ? (
                                                        <label className="flex items-center gap-2">
                                                            <input
                                                                type="checkbox"
                                                                checked={state?.mail_enabled ?? true}
                                                                disabled={!pref.canOptOutMail}
                                                                onChange={() => toggle(idx, 'mail_enabled')}
                                                            />
                                                            <span>Email{!pref.canOptOutMail ? ' (required)' : ''}</span>
                                                        </label>
                                                    ) : (
                                                        <span className="text-xs text-muted-foreground">
                                                            In-app only
                                                        </span>
                                                    )}
                                                    <label className="flex items-center gap-2">
                                                        <input
                                                            type="checkbox"
                                                            checked={state?.in_app_enabled ?? true}
                                                            disabled={!pref.canOptOutInApp}
                                                            onChange={() => toggle(idx, 'in_app_enabled')}
                                                        />
                                                        <span>In-app{!pref.canOptOutInApp ? ' (required)' : ''}</span>
                                                    </label>
                                                </div>
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        ))}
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
