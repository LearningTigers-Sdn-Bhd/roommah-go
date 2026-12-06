import { Download } from 'lucide-react';
import { useState } from 'react';

import { downloadReport } from '@/components/pms/reports/report-nav';
import { Button } from '@/components/ui/button';

export function ReportDownloads({
    url,
    payload,
    name,
}: {
    url: string;
    payload: Record<string, string | number | boolean>;
    name: string;
}) {
    const [exporting, setExporting] = useState<'csv' | 'pdf' | null>(null);
    const [error, setError] = useState('');
    async function download(format: 'csv' | 'pdf') {
        setError('');
        setExporting(format);
        try {
            await downloadReport(url, { ...payload, format }, `${name}.${format}`);
        } catch {
            setError(`Could not export ${format.toUpperCase()}.`);
        } finally {
            setExporting(null);
        }
    }
    return (
        <div className="flex flex-wrap items-center gap-2">
            {(['csv', 'pdf'] as const).map((format) => (
                <Button
                    key={format}
                    size="sm"
                    variant="outline"
                    disabled={exporting !== null}
                    loading={exporting === format}
                    onClick={() => void download(format)}
                >
                    <Download className="size-3.5" aria-hidden="true" />
                    {format.toUpperCase()}
                </Button>
            ))}
            {error && (
                <p className="text-sm text-destructive" role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}
