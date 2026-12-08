import type { CompanyBulkRow, EnumOption } from '@/components/pms/city-ledger/types';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import { TableCell } from '@/components/ui/table';

export function BulkDetailedCells({
    idx,
    row,
    countryItems,
    countryError,
    locked,
    update,
}: {
    idx: number;
    row: CompanyBulkRow;
    countryItems: EnumOption[];
    countryError?: string;
    locked: boolean;
    update: (key: number, patch: Partial<CompanyBulkRow>) => void;
}) {
    return (
        <>
            <TableCell className="align-top">
                <Input disabled={locked} value={row.brn} onChange={(e) => update(row.key, { brn: e.target.value })} />
            </TableCell>
            <TableCell className="align-top">
                <Input disabled={locked} value={row.tin} onChange={(e) => update(row.key, { tin: e.target.value })} />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.sst_registration_number}
                    onChange={(e) => update(row.key, { sst_registration_number: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.billing_address_line1}
                    onChange={(e) => update(row.key, { billing_address_line1: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.billing_address_line2}
                    onChange={(e) => update(row.key, { billing_address_line2: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.billing_city}
                    onChange={(e) => update(row.key, { billing_city: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.billing_postal_code}
                    onChange={(e) => update(row.key, { billing_postal_code: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <Input
                    disabled={locked}
                    value={row.billing_state_code}
                    onChange={(e) => update(row.key, { billing_state_code: e.target.value })}
                />
            </TableCell>
            <TableCell className="align-top">
                <div className="grid gap-1">
                    <Select
                        items={countryItems}
                        value={row.billing_country_code}
                        disabled={locked}
                        onValueChange={(v) => update(row.key, { billing_country_code: v ?? '' })}
                    >
                        <SelectTrigger aria-label={`Row ${idx + 1} country`}>
                            <SelectValue />
                        </SelectTrigger>
                        <SelectPopup>
                            {countryItems.map((o) => (
                                <SelectItem key={o.value} value={o.value}>
                                    {o.label}
                                </SelectItem>
                            ))}
                        </SelectPopup>
                    </Select>
                    {countryError && (
                        <p role="alert" className="text-xs text-destructive-foreground">
                            {countryError}
                        </p>
                    )}
                </div>
            </TableCell>
        </>
    );
}
