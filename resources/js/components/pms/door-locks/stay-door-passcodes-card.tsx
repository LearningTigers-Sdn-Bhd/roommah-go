import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import type { BadgeData } from '@/types/pms';

export type StayPasscodeItem = {
    id: number;
    lockName: string;
    status: BadgeData;
    startsAt: string;
    endsAt: string;
    error: string | null;
    hasCode: boolean;
    revealUrl: string;
    retryUrl: string;
};

export type StayDoorPasscodesProps = {
    items: StayPasscodeItem[];
    canManage: boolean;
    ttlockConfigured: boolean;
    syncUrl: string;
};

export function StayDoorPasscodesCard({ items, canManage, ttlockConfigured, syncUrl }: StayDoorPasscodesProps) {
    const [revealed, setRevealed] = useState<Record<number, string>>({});
    const disabledReason = ttlockConfigured ? null : 'Door locks are off: TTLock keys are not set.';

    function readXsrfToken(): string {
        const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
        return match ? decodeURIComponent(match[1]) : '';
    }

    async function revealCode(item: StayPasscodeItem) {
        const xsrf = readXsrfToken();
        const res = await fetch(item.revealUrl, {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'X-Requested-With': 'XMLHttpRequest',
                ...(xsrf ? { 'X-XSRF-TOKEN': xsrf } : {}),
            },
        });
        if (!res.ok) return;
        const data = (await res.json()) as { code?: string };
        if (data.code) {
            setRevealed((prev) => ({ ...prev, [item.id]: data.code! }));
        }
    }

    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                <div>
                    <CardTitle>Door passcodes</CardTitle>
                    <CardDescription>Every staff reveal is recorded in the activity log.</CardDescription>
                </div>
                {canManage && (
                    <Form action={syncUrl} method="post">
                        {({ processing }) => (
                            <Button
                                type="submit"
                                size="sm"
                                variant="outline"
                                disabled={Boolean(disabledReason)}
                                title={disabledReason ?? undefined}
                                loading={processing}
                            >
                                Sync passcode
                            </Button>
                        )}
                    </Form>
                )}
            </CardHeader>
            <CardContent>
                {items.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No door passcodes issued for this stay yet.</p>
                ) : (
                    <ul className="divide-y rounded-md border">
                        {items.map((item) => (
                            <li key={item.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                                <div className="flex flex-col gap-0.5">
                                    <div className="flex items-center gap-2">
                                        <span className="font-medium">{item.lockName}</span>
                                        <StatusBadge badge={item.status} />
                                    </div>
                                    <span className="font-mono text-xs tabular-nums text-muted-foreground">
                                        {revealed[item.id]
                                            ? `PIN: ${revealed[item.id]}`
                                            : item.hasCode
                                              ? 'PIN: ••••••'
                                              : 'No PIN'}
                                    </span>
                                    {item.error && <span className="text-xs text-destructive">{item.error}</span>}
                                </div>
                                <div className="flex items-center gap-2">
                                    {item.hasCode && !revealed[item.id] && (
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => void revealCode(item)}
                                        >
                                            Reveal PIN
                                        </Button>
                                    )}
                                    {canManage && item.status.value === 'failed' && (
                                        <Form action={item.retryUrl} method="post">
                                            {({ processing }) => (
                                                <Button
                                                    type="submit"
                                                    size="sm"
                                                    disabled={Boolean(disabledReason)}
                                                    title={disabledReason ?? undefined}
                                                    loading={processing}
                                                >
                                                    Retry
                                                </Button>
                                            )}
                                        </Form>
                                    )}
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
}
