import { Button as BaseButton } from '@base-ui/react/button';
import { Head, Link } from '@inertiajs/react';
import { useRef, useState } from 'react';

import {
    sendStaffRequest,
    staffRequestError,
    downloadStaffCredentials,
} from '@/components/pms/staff-bulk/send-staff-request';
import { StaffGrid, type StaffRow } from '@/components/pms/staff-bulk/staff-grid';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AppLayout } from '@/layouts/app-layout';

const formats = [
    { value: 'csv', label: 'Download CSV' },
    { value: 'xlsx', label: 'Download XLSX' },
    { value: 'pdf', label: 'Download PDF' },
    { value: 'text', label: 'Copy sign-in text' },
];

type Props = { roles: { id: number; name: string }[]; maxRows: number; staffUrl: string };

function emptyRow(key: number): StaffRow {
    return { key, name: '', email: '', role_id: null };
}

export default function StaffBulk({ roles, maxRows, staffUrl }: Props) {
    const nextKey = useRef(1);
    const [rows, setRows] = useState([emptyRow(0)]);
    const [format, setFormat] = useState('csv');
    const [busy, setBusy] = useState(false);
    const [errors, setErrors] = useState<Record<string, string[]>>({});
    const [status, setStatus] = useState<{ text: string; failed: boolean }>();
    const [created, setCreated] = useState(false);
    const [credentials, setCredentials] = useState('');
    const roleOptions = roles.map((role) => ({ value: String(role.id), label: role.name }));

    async function importFile(file: File) {
        setBusy(true);
        setStatus(undefined);
        setErrors({});
        try {
            const data = new FormData();
            data.append('file', file);
            const response = await sendStaffRequest(`${staffUrl}/import`, data);
            if (!response.ok) {
                const result = await staffRequestError(response);
                setStatus({ text: result.errors.file?.[0] ?? result.message, failed: true });
                return;
            }
            const preview: { rows: Omit<StaffRow, 'key'>[] } = await response.json();
            const filled = rows.filter((row) => row.name || row.email || row.role_id);
            if (filled.length + preview.rows.length > maxRows) {
                setStatus({ text: `The grid can contain up to ${maxRows} staff members.`, failed: true });
                return;
            }
            const combined = [...filled, ...preview.rows.map((row) => ({ ...row, key: nextKey.current++ }))];
            setRows(combined.length ? combined : [emptyRow(nextKey.current++)]);
            setStatus({ text: `Imported ${preview.rows.length} staff rows.`, failed: false });
        } catch {
            setStatus({ text: 'The file could not be imported. Try again.', failed: true });
        } finally {
            setBusy(false);
        }
    }

    async function submit() {
        setBusy(true);
        setStatus(undefined);
        setErrors({});
        try {
            const response = await sendStaffRequest(`${staffUrl}/bulk`, {
                format,
                rows: rows.map(({ name, email, role_id }) => ({ name, email, role_id: role_id ?? 0 })),
            });
            if (!response.ok) {
                const result = await staffRequestError(response);
                setErrors(result.errors);
                setStatus({
                    text: result.errors.rows?.[0] ?? result.errors.format?.[0] ?? result.message,
                    failed: true,
                });
                return;
            }
            if (format === 'text') setCredentials(await response.text());
            else await downloadStaffCredentials(response, format);
            setCreated(true);
            setStatus({ text: `${rows.length} staff accounts created. Share each password privately.`, failed: false });
        } catch {
            setStatus({
                text: 'The connection was interrupted. Check the staff list before trying again.',
                failed: true,
            });
        } finally {
            setBusy(false);
        }
    }

    return (
        <AppLayout title="Bulk add staff">
            <Head title="Bulk add staff" />
            <div className="grid gap-4">
                {status && (
                    <p role={status.failed ? 'alert' : 'status'} className="text-sm">
                        {status.text}
                    </p>
                )}
                {created ? (
                    <>
                        {credentials && (
                            <>
                                <Label htmlFor="staff-credentials">Sign-in details</Label>
                                <textarea
                                    readOnly
                                    id="staff-credentials"
                                    rows={8}
                                    value={credentials}
                                    className="w-full rounded-md border bg-background p-3 text-sm"
                                />
                                <div>
                                    <Button
                                        onClick={async () => {
                                            try {
                                                await navigator.clipboard.writeText(credentials);
                                                setStatus({ text: 'Sign-in details copied.', failed: false });
                                            } catch {
                                                setStatus({
                                                    text: 'Select the sign-in details and copy them manually.',
                                                    failed: true,
                                                });
                                            }
                                        }}
                                    >
                                        Copy all
                                    </Button>
                                </div>
                            </>
                        )}
                        <div>
                            <Link href={staffUrl} className={buttonVariants({ variant: 'outline' })}>
                                Done
                            </Link>
                        </div>
                    </>
                ) : (
                    <>
                        <div className="flex flex-wrap items-end gap-3">
                            <div className="grid gap-1.5">
                                <Label htmlFor="staff-import">Upload CSV or XLSX</Label>
                                <Input
                                    id="staff-import"
                                    type="file"
                                    accept=".csv,.xlsx"
                                    disabled={busy}
                                    onChange={(event) => {
                                        const file = event.target.files?.[0];
                                        if (file) void importFile(file);
                                        event.target.value = '';
                                    }}
                                />
                            </div>
                            <a
                                href={`${staffUrl}/import-template/csv`}
                                className={buttonVariants({ variant: 'outline' })}
                                download
                            >
                                CSV template
                            </a>
                            <a
                                href={`${staffUrl}/import-template/xlsx`}
                                className={buttonVariants({ variant: 'outline' })}
                                download
                            >
                                XLSX template
                            </a>
                        </div>
                        <StaffGrid
                            rows={rows}
                            roleOptions={roleOptions}
                            errors={errors}
                            locked={busy}
                            update={(key, next) =>
                                setRows((current) =>
                                    current.map((row) => (row.key === key ? { ...row, ...next } : row)),
                                )
                            }
                            remove={(key) => {
                                setErrors({});
                                setRows((current) => current.filter((row) => row.key !== key));
                            }}
                        />
                        <div>
                            <Button
                                variant="outline"
                                disabled={busy || rows.length >= maxRows}
                                onClick={() => setRows((current) => [...current, emptyRow(nextKey.current++)])}
                            >
                                Add row
                            </Button>
                        </div>
                        <div className="flex flex-wrap items-end gap-3">
                            <div className="grid gap-1.5">
                                <Label htmlFor="staff-handoff">Password handoff</Label>
                                <Select
                                    name="format"
                                    items={formats}
                                    value={format}
                                    disabled={busy}
                                    onValueChange={(value) => value && setFormat(value)}
                                >
                                    <SelectTrigger id="staff-handoff">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {formats.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <Button
                                loading={busy}
                                disabled={busy || roles.length === 0}
                                render={<BaseButton focusableWhenDisabled />}
                                onClick={() => void submit()}
                            >
                                Create {rows.length} staff
                            </Button>
                            <Link href={staffUrl} className={buttonVariants({ variant: 'outline' })}>
                                Cancel
                            </Link>
                        </div>
                        <p className="text-sm text-muted-foreground">
                            Temporary passwords expire in 14 days. Save or copy them when you create the accounts.
                        </p>
                    </>
                )}
            </div>
        </AppLayout>
    );
}
