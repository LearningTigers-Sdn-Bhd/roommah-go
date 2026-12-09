import { router } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { downloadReport } from '@/lib/report-download';
import { TransportInput } from './fields';
import type { BoardDirection, Option } from '@/types/transport';

export function BoardControls({
    url,
    date,
    directions,
    direction,
    change,
    ids,
}: {
    url: string;
    date: string;
    directions: Option[];
    direction: BoardDirection;
    change: (direction: BoardDirection) => void;
    ids: number[];
}) {
    const [day, setDay] = useState(date);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    async function exportManifest(format: 'csv' | 'pdf') {
        setBusy(true);
        setError('');
        try {
            await downloadReport(url + '/manifest', { date, direction, format, leg_ids: ids }, 'manifest.' + format);
        } catch {
            setError('The manifest could not be downloaded. Try again.');
        } finally {
            setBusy(false);
        }
    }
    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <form
                    className="flex items-end gap-2"
                    onSubmit={(event) => {
                        event.preventDefault();
                        router.get(url, { date: day });
                    }}
                >
                    <TransportInput
                        label="Travel date"
                        name="date"
                        type="date"
                        value={day}
                        required
                        onChange={(event) => setDay(event.target.value)}
                    />
                    <Button type="submit" variant="outline">
                        Go
                    </Button>
                </form>
                <div className="flex flex-wrap gap-2">
                    <Button size="sm" variant="outline" disabled={busy} onClick={() => void exportManifest('csv')}>
                        Download CSV
                    </Button>
                    <Button size="sm" variant="outline" disabled={busy} onClick={() => void exportManifest('pdf')}>
                        Download PDF
                    </Button>
                </div>
            </div>
            <div className="flex flex-wrap gap-2" role="group" aria-label="Trip direction">
                {[{ value: 'both', label: 'Both directions' }, ...directions].map((item) => (
                    <Button
                        key={item.value}
                        type="button"
                        size="sm"
                        variant={direction === item.value ? 'default' : 'outline'}
                        aria-pressed={direction === item.value}
                        onClick={() => change(item.value as BoardDirection)}
                    >
                        {item.label}
                    </Button>
                ))}
                {ids.length > 0 && (
                    <p className="self-center text-sm text-muted-foreground">{ids.length} selected for export</p>
                )}
            </div>
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}
