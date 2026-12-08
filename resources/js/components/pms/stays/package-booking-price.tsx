import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { jsonRequest } from '@/lib/json-request';

type Quote = {
    total: string;
    paying_pax: number;
    rooms: { unit_type_name: string; total: string; parts: { label: string; amount: string; quantity: number }[] }[];
};

type Props = {
    url: string;
    currency: string;
    body: unknown;
    canOverride: boolean;
    total: string;
    reason: string;
    changeTotal: (value: string) => void;
    changeReason: (value: string) => void;
};

export function PackageBookingPrice({
    url,
    currency,
    body,
    canOverride,
    total,
    reason,
    changeTotal,
    changeReason,
}: Props) {
    const key = JSON.stringify(body);
    const [result, setResult] = useState<{ key: string; quote?: Quote; error?: string }>();
    const [loading, setLoading] = useState(false);
    const current = result?.key === key ? result : undefined;
    const quote = current?.quote;

    async function refresh() {
        setLoading(true);
        try {
            setResult({ key, quote: await jsonRequest<Quote>(url, 'POST', body) });
        } catch (error) {
            setResult({ key, error: error instanceof Error ? error.message : 'Could not quote this package.' });
        } finally {
            setLoading(false);
        }
    }

    return (
        <div className="grid gap-3">
            <Button type="button" variant="outline" onClick={() => void refresh()} loading={loading} disabled={loading}>
                Get package price
            </Button>
            {current?.error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {current.error}
                </p>
            )}
            {quote && (
                <div className="grid gap-2 text-sm tabular-nums">
                    <p>{quote.paying_pax} paying guests</p>
                    {quote.rooms?.map((room, index) => (
                        <div key={index}>
                            <p className="font-medium">
                                {room.unit_type_name} · {currency} {room.total}
                            </p>
                            {room.parts?.map((part, partIndex) => (
                                <p key={partIndex}>
                                    {part.quantity} × {part.label} · {currency} {part.amount}
                                </p>
                            ))}
                        </div>
                    ))}
                    <p className="font-medium">
                        Package total {currency} {quote.total}
                    </p>
                </div>
            )}
            {canOverride && (
                <Label className="grid gap-1.5">
                    Override total ({currency})
                    <Input
                        type="number"
                        min={0}
                        step="0.01"
                        value={total}
                        onChange={(event) => changeTotal(event.target.value)}
                    />
                </Label>
            )}
            {canOverride && total && (
                <Label className="grid gap-1.5">
                    Override reason
                    <Input value={reason} onChange={(event) => changeReason(event.target.value)} required />
                </Label>
            )}
        </div>
    );
}
