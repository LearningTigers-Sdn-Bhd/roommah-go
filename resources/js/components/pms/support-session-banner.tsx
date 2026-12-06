import { Form, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';

type PageProps = {
    supportSession?: { staff: string; reason: string; expiresAt: string };
};

export function SupportSessionBanner() {
    const { supportSession } = usePage<PageProps>().props;
    if (!supportSession) {
        return null;
    }
    const expiry = new Intl.DateTimeFormat('en-MY', {
        timeZone: 'Asia/Kuala_Lumpur',
        hour: 'numeric',
        minute: '2-digit',
    }).format(new Date(supportSession.expiresAt));
    return (
        <div className="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-2 border-b border-warning/30 bg-background px-4 py-2 text-sm">
            <p>
                <strong>Support access</strong> · Viewing as {supportSession.staff} until {expiry} MYT ·{' '}
                {supportSession.reason}
            </p>
            <Form action="/support/session" method="delete">
                {({ processing }) => (
                    <Button type="submit" variant="outline" size="sm" loading={processing}>
                        End support access
                    </Button>
                )}
            </Form>
        </div>
    );
}
