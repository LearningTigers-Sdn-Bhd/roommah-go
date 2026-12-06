import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';

export function PropertyBatch({ action }: { action: string }) {
    const [rows, setRows] = useState('property,owner,email\n');
    const [busy, setBusy] = useState(false);
    const [status, setStatus] = useState('');
    const [failed, setFailed] = useState(false);

    async function submit() {
        setBusy(true);
        setStatus('');
        setFailed(false);
        try {
            const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));
            const response = await fetch(action, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(cookie?.slice(11) ?? ''),
                },
                body: JSON.stringify({ rows }),
            });
            if (!response.ok || !response.headers.get('Content-Type')?.includes('text/csv')) {
                const error: { message?: string; errors?: { rows?: string[] } } = await response
                    .json()
                    .catch(() => ({}));
                setFailed(true);
                setStatus(error.errors?.rows?.[0] ?? error.message ?? 'Could not create the properties.');
                return;
            }
            const url = URL.createObjectURL(await response.blob());
            const download = document.createElement('a');
            download.href = url;
            download.download = 'roommah-owner-passwords.csv';
            download.click();
            setTimeout(() => URL.revokeObjectURL(url), 1000);
            setRows('property,owner,email\n');
            setStatus('Properties created. Share each temporary password privately with its owner.');
        } catch {
            setFailed(true);
            setStatus('The connection was interrupted. Check your property list before trying again.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Create properties and owners</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
                <Label htmlFor="partner-owners">Paste CSV with property, owner and email columns</Label>
                <textarea
                    id="partner-owners"
                    className="min-h-28 rounded-md border bg-background p-2 font-mono text-sm"
                    value={rows}
                    onChange={(event) => setRows(event.target.value)}
                />
                <p className="text-sm text-muted-foreground">
                    Download the passwords when you create the batch. They expire in 14 days.
                </p>
                <Button type="button" className="self-start" loading={busy} onClick={() => void submit()}>
                    Create and download passwords
                </Button>
                {status && (
                    <p role={failed ? 'alert' : 'status'} className="text-sm">
                        {status}
                    </p>
                )}
            </CardContent>
        </Card>
    );
}
