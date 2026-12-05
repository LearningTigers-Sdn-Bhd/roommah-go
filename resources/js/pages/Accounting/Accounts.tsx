import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { AccountingNav } from '@/components/pms/accounting/accounting-nav';
import { CommissionField, FinanceFormErrors } from '@/components/pms/commissions/commission-fields';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Code = { id: number; code: string; name: string; kind: string; gl_account_code: string | null; active: boolean };
type Props = { base: string; setupStatus: string; codes: Code[] | null };

const groups = ['charge', 'tax', 'payment', 'adjustment'] as const;

export default function Accounts({ base, setupStatus, codes }: Props) {
    const [query, setQuery] = useState('');
    const [unmapped, setUnmapped] = useState(false);
    const all = codes ?? [];
    const form = useForm<{ mappings: Record<string, string> }>({
        mappings: Object.fromEntries(all.map((code) => [String(code.id), code.gl_account_code ?? ''])),
    });
    const visible = all.filter(
        (code) =>
            (!unmapped || !code.gl_account_code) &&
            `${code.code} ${code.name} ${form.data.mappings[code.id]}`
                .toLowerCase()
                .includes(query.trim().toLowerCase()),
    );
    const mapCount = Object.values(form.data.mappings).filter((value) => value.trim()).length;
    return (
        <AppLayout title="Accounting">
            <AccountingNav base={base} active="accounts" status={setupStatus} />
            <div className="flex flex-wrap items-end gap-4">
                <CommissionField
                    label="Find an account"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                />
                <label className="mb-2 text-sm">
                    <input type="checkbox" checked={unmapped} onChange={(event) => setUnmapped(event.target.checked)} />{' '}
                    Unmapped only
                </label>
                <p className="mb-2 text-sm text-muted-foreground">
                    {mapCount} of {all.length} mapped
                </p>
            </div>
            {visible.length === 0 && <p className="text-sm text-muted-foreground">No transaction codes match.</p>}
            {groups.map((kind) => {
                const rows = visible.filter((code) => code.kind === kind);
                if (!rows.length) return null;
                return (
                    <section className="grid gap-2" key={kind}>
                        <h2 className="font-medium capitalize">{kind}</h2>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Transaction code</TableHead>
                                    <TableHead>Label</TableHead>
                                    <TableHead>Bukku account code</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((code) => (
                                    <TableRow key={code.id}>
                                        <TableCell className="font-mono">{code.code}</TableCell>
                                        <TableCell>
                                            {code.name}
                                            {!code.active && ' (inactive)'}
                                        </TableCell>
                                        <TableCell>
                                            <Input
                                                aria-label={`Account for ${code.code}`}
                                                className="max-w-52"
                                                maxLength={40}
                                                value={form.data.mappings[code.id]}
                                                onChange={(event) =>
                                                    form.setData('mappings', {
                                                        ...form.data.mappings,
                                                        [code.id]: event.target.value,
                                                    })
                                                }
                                            />
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </section>
                );
            })}
            <FinanceFormErrors errors={form.errors} />
            <Button
                type="button"
                className="self-start"
                disabled={form.processing || !form.isDirty}
                onClick={() =>
                    form.put(`${base}/mappings`, { preserveScroll: true, onSuccess: () => form.setDefaults() })
                }
            >
                Save mappings
            </Button>
        </AppLayout>
    );
}
