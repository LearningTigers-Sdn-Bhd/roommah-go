import { X } from 'lucide-react';

import { BulkDetailedCells } from '@/components/pms/city-ledger/company-bulk-detailed-cells';
import type { CompanyBulkRow, EnumOption } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export function CompanyBulkGrid({
    rows,
    detailed,
    types,
    markets,
    countries,
    currency,
    errors,
    locked,
    update,
    remove,
}: {
    rows: CompanyBulkRow[];
    detailed: boolean;
    types: EnumOption[];
    markets: EnumOption[];
    countries: EnumOption[];
    currency: string;
    errors: Record<string, string>;
    locked: boolean;
    update: (key: number, patch: Partial<CompanyBulkRow>) => void;
    remove: (key: number) => void;
}) {
    const typeItems = [{ value: '', label: 'Choose type' }, ...types];
    const marketItems = [{ value: '', label: 'Not set' }, ...markets];
    const countryItems = [{ value: '', label: 'Not set' }, ...countries];
    const err = (i: number, field: string, row: CompanyBulkRow) =>
        errors[`rows.${i}.${field}`] ?? row.problems?.[field];

    return (
        <div className="overflow-x-auto rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead className="w-10">#</TableHead>
                        <TableHead className="min-w-44">Name</TableHead>
                        <TableHead className="min-w-36">Type</TableHead>
                        <TableHead className="min-w-32">Market</TableHead>
                        <TableHead className="min-w-44">Email</TableHead>
                        <TableHead className="min-w-36">Phone</TableHead>
                        <TableHead className="min-w-44">Portal login email</TableHead>
                        <TableHead className="min-w-32">Free cancellation days</TableHead>
                        <TableHead className="min-w-32">Credit limit ({currency})</TableHead>
                        <TableHead className="min-w-24">Terms (d)</TableHead>
                        <TableHead className="min-w-24">Direct bill</TableHead>
                        {detailed && (
                            <>
                                <TableHead className="min-w-32">BRN</TableHead>
                                <TableHead className="min-w-32">TIN</TableHead>
                                <TableHead className="min-w-32">SST</TableHead>
                                <TableHead className="min-w-44">Address 1</TableHead>
                                <TableHead className="min-w-36">Address 2</TableHead>
                                <TableHead className="min-w-32">City</TableHead>
                                <TableHead className="min-w-28">Postcode</TableHead>
                                <TableHead className="min-w-28">State</TableHead>
                                <TableHead className="min-w-36">Country</TableHead>
                            </>
                        )}
                        <TableHead className="w-10" />
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rows.map((row, idx) => (
                        <TableRow key={row.key}>
                            <TableCell className="text-muted-foreground tabular-nums">{idx + 1}</TableCell>
                            <Cell error={err(idx, 'name', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} name`}
                                    disabled={locked}
                                    value={row.name}
                                    onChange={(e) => update(row.key, { name: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'type', row)}>
                                <Select
                                    items={typeItems}
                                    value={row.type}
                                    disabled={locked}
                                    onValueChange={(v) => update(row.key, { type: v ?? '' })}
                                >
                                    <SelectTrigger aria-label={`Row ${idx + 1} type`}>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {typeItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </Cell>
                            <Cell error={err(idx, 'market', row)}>
                                <Select
                                    items={marketItems}
                                    value={row.market}
                                    disabled={locked}
                                    onValueChange={(v) => update(row.key, { market: v ?? '' })}
                                >
                                    <SelectTrigger aria-label={`Row ${idx + 1} market`}>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {marketItems.map((o) => (
                                            <SelectItem key={o.value} value={o.value}>
                                                {o.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </Cell>
                            <Cell error={err(idx, 'contact_email', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} email`}
                                    disabled={locked}
                                    value={row.contact_email}
                                    onChange={(e) => update(row.key, { contact_email: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'contact_phone', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} phone`}
                                    disabled={locked}
                                    value={row.contact_phone}
                                    onChange={(e) => update(row.key, { contact_phone: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'portal_email', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} portal login email`}
                                    type="email"
                                    disabled={locked}
                                    value={row.portal_email}
                                    onChange={(e) => update(row.key, { portal_email: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'portal_cancel_cutoff_days', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} free cancellation days`}
                                    inputMode="numeric"
                                    disabled={locked}
                                    value={row.portal_cancel_cutoff_days}
                                    onChange={(e) => update(row.key, { portal_cancel_cutoff_days: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'credit_limit', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} credit limit`}
                                    inputMode="decimal"
                                    disabled={locked}
                                    value={row.credit_limit}
                                    onChange={(e) => update(row.key, { credit_limit: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'payment_terms_days', row)}>
                                <Input
                                    aria-label={`Row ${idx + 1} payment terms`}
                                    inputMode="numeric"
                                    disabled={locked}
                                    value={row.payment_terms_days}
                                    onChange={(e) => update(row.key, { payment_terms_days: e.target.value })}
                                />
                            </Cell>
                            <Cell error={err(idx, 'direct_bill_enabled', row)}>
                                <input
                                    type="checkbox"
                                    aria-label={`Row ${idx + 1} direct billing`}
                                    className="size-4 accent-primary"
                                    disabled={locked}
                                    checked={row.direct_bill_enabled}
                                    onChange={(e) => update(row.key, { direct_bill_enabled: e.target.checked })}
                                />
                            </Cell>
                            {detailed && (
                                <BulkDetailedCells
                                    idx={idx}
                                    row={row}
                                    countryItems={countryItems}
                                    countryError={err(idx, 'billing_country_code', row)}
                                    locked={locked}
                                    update={update}
                                />
                            )}
                            <TableCell>
                                <Button
                                    type="button"
                                    size="icon"
                                    variant="ghost"
                                    aria-label={`Remove row ${idx + 1}`}
                                    disabled={locked || rows.length <= 1}
                                    onClick={() => remove(row.key)}
                                >
                                    <X className="size-4" aria-hidden="true" />
                                </Button>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </div>
    );
}

function Cell({ error, children }: { error?: string; children: React.ReactNode }) {
    return (
        <TableCell className="align-top">
            <div className="grid gap-1">
                {children}
                {error && (
                    <p role="alert" className="text-xs text-destructive-foreground">
                        {error}
                    </p>
                )}
            </div>
        </TableCell>
    );
}
