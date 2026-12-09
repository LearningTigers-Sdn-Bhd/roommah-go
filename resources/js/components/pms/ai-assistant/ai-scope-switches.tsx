import { router } from '@inertiajs/react';
import { useState } from 'react';

import type { AiScopeItem } from '@/components/pms/ai-assistant/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export function AiScopeSwitches({
    base,
    kind,
    scopes,
    hasKey,
}: {
    base: string;
    kind: 'place' | 'capability';
    scopes: AiScopeItem[];
    hasKey: boolean;
}) {
    const [values, setValues] = useState<Record<string, boolean>>(() =>
        Object.fromEntries(scopes.map((item) => [item.scope, item.enabled])),
    );
    const [processing, setProcessing] = useState(false);

    const disabled = kind === 'place' && !hasKey;
    const title = kind === 'place' ? 'Places' : 'Capabilities';
    const description =
        kind === 'place'
            ? 'Choose where the assistant answers guests and staff.'
            : 'Choose which tools the assistant may use across its enabled places.';

    function submit(event: React.FormEvent) {
        event.preventDefault();
        if (scopes.length === 0) {
            return;
        }
        setProcessing(true);
        router.put(
            `${base}/scopes`,
            { scopes: values },
            {
                preserveScroll: true,
                onFinish: () => setProcessing(false),
            },
        );
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
                <CardDescription>{description}</CardDescription>
            </CardHeader>
            <CardContent>
                {scopes.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        No {kind === 'place' ? 'places' : 'capabilities'} are enabled for this property yet. Ask Roommah
                        support to allow them.
                    </p>
                ) : (
                    <form onSubmit={submit} className="flex flex-col gap-4">
                        <div className="flex flex-col gap-3">
                            {scopes.map((item) => {
                                const checked = values[item.scope] ?? item.enabled;
                                return (
                                    <label
                                        key={item.scope}
                                        className="flex items-start justify-between gap-4 rounded-lg border p-3.5"
                                    >
                                        <div className="flex flex-col gap-1">
                                            <span className="text-sm font-medium">{item.label}</span>
                                            <span className="text-sm text-muted-foreground">{item.description}</span>
                                            {item.note && (
                                                <span className="text-xs text-muted-foreground">{item.note}</span>
                                            )}
                                        </div>
                                        <input
                                            type="checkbox"
                                            className="mt-1 size-4 shrink-0 accent-primary"
                                            checked={checked}
                                            disabled={disabled}
                                            aria-label={item.label}
                                            onChange={(e) =>
                                                setValues((prev) => ({
                                                    ...prev,
                                                    [item.scope]: e.target.checked,
                                                }))
                                            }
                                        />
                                    </label>
                                );
                            })}
                        </div>
                        <div className="flex justify-end">
                            <Button type="submit" disabled={disabled} loading={processing}>
                                Save switches
                            </Button>
                        </div>
                    </form>
                )}
            </CardContent>
        </Card>
    );
}
