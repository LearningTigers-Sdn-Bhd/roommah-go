import { Head, Link, router } from '@inertiajs/react';
import { useRef, useState } from 'react';

import {
    CompanyPortalCredentials,
    type PortalCredential,
} from '@/components/pms/city-ledger/company-portal-credential';
import { JsonRequestError, jsonRequest } from '@/lib/json-request';

import { CompanyBulkGrid } from '@/components/pms/city-ledger/company-bulk-grid';
import {
    BULK_MODE_STORAGE_KEY,
    emptyBulkRow,
    hasDetailedValues,
    toBulkSubmitPayload,
    uploadCompanyImport,
} from '@/components/pms/city-ledger/company-bulk-helpers';
import type { CompanyBulkRow, EnumOption } from '@/components/pms/city-ledger/types';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    types: EnumOption[];
    markets: EnumOption[];
    modes: EnumOption[];
    countries: EnumOption[];
    maxRows: number;
    currency: string;
    urls: { index: string; store: string; import: string; templateCsv: string; templateXlsx: string };
};

export default function CompaniesBulk({ types, markets, modes, countries, maxRows, currency, urls }: Props) {
    const nextKey = useRef(1);
    const [mode, setMode] = useState<'simple' | 'detailed'>(() =>
        typeof window !== 'undefined' && window.localStorage.getItem(BULK_MODE_STORAGE_KEY) === 'detailed'
            ? 'detailed'
            : 'simple',
    );
    const [rows, setRows] = useState<CompanyBulkRow[]>([emptyBulkRow(0)]);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [status, setStatus] = useState<{ text: string; failed: boolean } | null>(null);
    const [busy, setBusy] = useState(false);
    const [handoff, setHandoff] = useState<{ credentials: PortalCredential[]; url: string } | null>(null);

    const hiddenCount = mode === 'simple' ? rows.filter(hasDetailedValues).length : 0;

    function switchMode(next: 'simple' | 'detailed') {
        setMode(next);
        if (typeof window !== 'undefined') window.localStorage.setItem(BULK_MODE_STORAGE_KEY, next);
    }

    async function importFile(file: File) {
        setBusy(true);
        setStatus(null);
        setErrors({});
        try {
            const result = await uploadCompanyImport(urls.import, file);
            if (!result.ok) {
                setStatus({ text: result.error, failed: true });
                return;
            }
            if (result.preview.mode === 'detailed') switchMode('detailed');
            const filled = rows.filter((r) => r.name.trim() !== '');
            if (filled.length + result.preview.rows.length > maxRows) {
                setStatus({ text: `The grid can hold up to ${maxRows} companies.`, failed: true });
                return;
            }
            const merged = [...filled, ...result.preview.rows.map((r) => ({ ...r, key: nextKey.current++ }))];
            setRows(merged.length > 0 ? merged : [emptyBulkRow(nextKey.current++)]);
            setStatus({ text: `Imported ${result.preview.rows.length} rows.`, failed: false });
        } finally {
            setBusy(false);
        }
    }

    async function submit() {
        setBusy(true);
        setStatus(null);
        setErrors({});
        try {
            const result = await jsonRequest<{ url: string; credentials: PortalCredential[] }>(
                urls.store,
                'POST',
                {
                    rows: toBulkSubmitPayload(rows),
                },
                { 'X-Roommah-Credential-Handoff': '1' },
            );
            if (result.credentials.length) setHandoff(result);
            else router.visit(result.url);
        } catch (error) {
            if (error instanceof JsonRequestError) setErrors(error.fields);
            setStatus({
                text: error instanceof Error ? error.message : 'Fix the highlighted rows and try again.',
                failed: true,
            });
        } finally {
            setBusy(false);
        }
    }

    return (
        <AppLayout title="Bulk add companies">
            {handoff && (
                <CompanyPortalCredentials
                    credentials={handoff.credentials}
                    onClose={() => {
                        const url = handoff.url;
                        setHandoff(null);
                        router.visit(url);
                    }}
                />
            )}
            <Head title="Bulk add companies" />
            <div className="grid gap-4">
                {status && (
                    <p
                        role={status.failed ? 'alert' : 'status'}
                        className={status.failed ? 'text-sm text-destructive-foreground' : 'text-sm text-foreground'}
                    >
                        {status.text}
                    </p>
                )}
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div className="flex items-center gap-1 rounded-lg border p-1">
                        {modes.map((item) => (
                            <Button
                                key={item.value}
                                type="button"
                                size="sm"
                                variant={mode === item.value ? 'secondary' : 'ghost'}
                                onClick={() => switchMode(item.value === 'detailed' ? 'detailed' : 'simple')}
                            >
                                {item.label}
                            </Button>
                        ))}
                    </div>
                    <div className="flex flex-wrap items-end gap-2">
                        <div className="grid gap-1">
                            <Label htmlFor="company-import">Upload CSV / XLSX</Label>
                            <Input
                                id="company-import"
                                type="file"
                                accept=".csv,.xlsx"
                                disabled={busy}
                                onChange={(e) => {
                                    const file = e.target.files?.[0];
                                    if (file) void importFile(file);
                                    e.target.value = '';
                                }}
                            />
                        </div>
                        <a
                            href={`${urls.templateCsv}?mode=${mode}`}
                            className={buttonVariants({ variant: 'outline' })}
                            download
                        >
                            CSV template
                        </a>
                        <a
                            href={`${urls.templateXlsx}?mode=${mode}`}
                            className={buttonVariants({ variant: 'outline' })}
                            download
                        >
                            XLSX template
                        </a>
                    </div>
                </div>
                {hiddenCount > 0 && (
                    <p className="text-xs text-muted-foreground">
                        {hiddenCount} {hiddenCount === 1 ? 'row has' : 'rows have'} tax or billing address values hidden
                        in Simple mode. They will still be saved.
                    </p>
                )}
                <CompanyBulkGrid
                    rows={rows}
                    detailed={mode === 'detailed'}
                    types={types}
                    markets={markets}
                    countries={countries}
                    currency={currency}
                    errors={errors}
                    locked={busy}
                    update={(key, patch) =>
                        setRows((current) => current.map((r) => (r.key === key ? { ...r, ...patch } : r)))
                    }
                    remove={(key) => {
                        setErrors({});
                        setRows((current) => current.filter((r) => r.key !== key));
                    }}
                />
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <Button
                        type="button"
                        variant="outline"
                        disabled={busy || rows.length >= maxRows}
                        onClick={() => setRows((current) => [...current, emptyBulkRow(nextKey.current++)])}
                    >
                        Add row
                    </Button>
                    <div className="flex items-center gap-2">
                        <Link href={urls.index} className={buttonVariants({ variant: 'outline' })}>
                            Cancel
                        </Link>
                        <Button type="button" loading={busy} onClick={submit}>
                            Create {rows.length} {rows.length === 1 ? 'company' : 'companies'}
                        </Button>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
